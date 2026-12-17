package i18n

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

const DefaultLang = "en_US"

// PackFile is the JSON format for backend/i18n/<lang>.json and <addon>/i18n/<lang>.json.
type PackFile struct {
	Code       string            `json:"code"`
	Name       string            `json:"name"`
	NativeName string            `json:"native_name"`
	Direction  string            `json:"direction,omitempty"`
	Messages   map[string]string `json:"messages"`
}

// LangInfo describes an installed or available language pack (mirrors Odoo's res.lang).
type LangInfo struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	NativeName string `json:"native_name"`
	Direction  string `json:"direction"`
	Active     bool   `json:"active"`
	IsDefault  bool   `json:"is_default"`
	TermCount  int    `json:"term_count"`
}

// Manager manages Odoo-style language packs (en_US canonical source + loadable packs like zh_CN, ja_JP).
type Manager struct {
	mu           sync.RWMutex
	baseDir      string
	addonsPaths  []string
	langs        map[string]*LangInfo
	catalogs     map[string]map[string]string
	inlineExtras map[string]map[string]string
}

func NewManager() *Manager {
	m := &Manager{
		baseDir:      "./i18n",
		langs:        make(map[string]*LangInfo),
		catalogs:     make(map[string]map[string]string),
		inlineExtras: make(map[string]map[string]string),
	}
	m.langs[DefaultLang] = &LangInfo{
		Code:       DefaultLang,
		Name:       "English (US)",
		NativeName: "English (US)",
		Direction:  "ltr",
		Active:     true,
		IsDefault:  true,
		TermCount:  0,
	}
	return m
}

// Configure sets the core i18n directory and addon scan paths, and discovers available language packs.
func (m *Manager) Configure(baseDir string, addonsPaths []string) error {
	m.mu.Lock()
	if strings.TrimSpace(baseDir) != "" {
		m.baseDir = baseDir
	}
	m.addonsPaths = append([]string(nil), addonsPaths...)
	m.mu.Unlock()
	return m.DiscoverPacks()
}

// RegisterInlineTranslations merges declarative manifest.json inline translations into a language pack.
func (m *Manager) RegisterInlineTranslations(lang string, msgs map[string]string) {
	if lang == "" || len(msgs) == 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.inlineExtras[lang] == nil {
		m.inlineExtras[lang] = make(map[string]string, len(msgs))
	}
	for k, v := range msgs {
		m.inlineExtras[lang][k] = v
	}
	if cat, ok := m.catalogs[lang]; ok {
		for k, v := range msgs {
			cat[k] = v
		}
		if info, exists := m.langs[lang]; exists {
			info.TermCount = len(cat)
		}
	}
}

// DiscoverPacks scans baseDir for *.json language pack headers so they appear as loadable packs.
func (m *Manager) DiscoverPacks() error {
	m.mu.RLock()
	baseDir := m.baseDir
	m.mu.RUnlock()

	entries, err := os.ReadDir(baseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(baseDir, entry.Name()))
		if err != nil {
			continue
		}
		var pack PackFile
		if err := json.Unmarshal(raw, &pack); err != nil {
			continue
		}
		if pack.Code == "" {
			pack.Code = strings.TrimSuffix(entry.Name(), ".json")
		}
		if pack.Direction == "" {
			pack.Direction = "ltr"
		}

		m.mu.Lock()
		existing, exists := m.langs[pack.Code]
		if !exists {
			m.langs[pack.Code] = &LangInfo{
				Code:       pack.Code,
				Name:       pack.Name,
				NativeName: pack.NativeName,
				Direction:  pack.Direction,
				Active:     pack.Code == DefaultLang,
				IsDefault:  pack.Code == DefaultLang,
				TermCount:  len(pack.Messages),
			}
		} else {
			if pack.Name != "" {
				existing.Name = pack.Name
			}
			if pack.NativeName != "" {
				existing.NativeName = pack.NativeName
			}
			if existing.TermCount == 0 {
				existing.TermCount = len(pack.Messages)
			}
		}
		m.mu.Unlock()
	}
	return nil
}

// SyncFromDB synchronizes active language pack states with PostgreSQL res_lang and loads active packs.
func (m *Manager) SyncFromDB(ctx context.Context) error {
	_ = m.DiscoverPacks()

	hasTable, err := schema.HasTable(ctx, "res_lang")
	if err != nil || !hasTable {
		return nil
	}

	// Ensure all discovered packs exist in res_lang.
	for _, info := range m.ListLanguages() {
		_, _ = db.Exec(ctx, `
			INSERT INTO res_lang (code, name, native_name, direction, active, is_default, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW())
			ON CONFLICT (code) DO NOTHING
		`, info.Code, info.Name, info.NativeName, info.Direction, info.Active, info.IsDefault)
	}

	type langRow struct {
		Code       string `db:"code"`
		Name       string `db:"name"`
		NativeName string `db:"native_name"`
		Direction  string `db:"direction"`
		Active     bool   `db:"active"`
		IsDefault  bool   `db:"is_default"`
	}
	rows, err := db.Select[langRow](ctx, `
		SELECT code, name, COALESCE(native_name, name) AS native_name, COALESCE(direction, 'ltr') AS direction, active, is_default
		FROM res_lang WHERE deleted_at IS NULL
	`)
	if err != nil {
		return err
	}

	var activeCodes []string
	m.mu.Lock()
	for _, r := range rows {
		info, ok := m.langs[r.Code]
		if !ok {
			info = &LangInfo{Code: r.Code}
			m.langs[r.Code] = info
		}
		info.Name = r.Name
		info.NativeName = r.NativeName
		info.Direction = r.Direction
		info.Active = r.Active || r.Code == DefaultLang
		info.IsDefault = r.IsDefault || r.Code == DefaultLang
		if info.Active && r.Code != DefaultLang {
			activeCodes = append(activeCodes, r.Code)
		}
	}
	m.mu.Unlock()

	for _, code := range activeCodes {
		_ = m.loadCatalogFiles(code)
	}
	return nil
}

// LoadPack installs/activates a language pack (Odoo "Load a Translation") from core i18n/ and addons i18n/.
func (m *Manager) LoadPack(ctx context.Context, code string) (*LangInfo, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, fmt.Errorf("language code is required")
	}
	if code == DefaultLang {
		m.mu.RLock()
		info := *m.langs[DefaultLang]
		m.mu.RUnlock()
		return &info, nil
	}

	if err := m.loadCatalogFiles(code); err != nil {
		return nil, err
	}

	m.mu.Lock()
	info, ok := m.langs[code]
	if !ok {
		info = &LangInfo{Code: code, Name: code, NativeName: code, Direction: "ltr"}
		m.langs[code] = info
	}
	info.Active = true
	info.TermCount = len(m.catalogs[code])
	copied := *info
	m.mu.Unlock()

	if hasTable, _ := schema.HasTable(ctx, "res_lang"); hasTable {
		_, _ = db.Exec(ctx, `
			INSERT INTO res_lang (code, name, native_name, direction, active, is_default, created_at, updated_at)
			VALUES (?, ?, ?, ?, true, false, NOW(), NOW())
			ON CONFLICT (code) DO UPDATE SET active = true, updated_at = NOW()
		`, copied.Code, copied.Name, copied.NativeName, copied.Direction)
	}
	return &copied, nil
}

// UnloadPack deactivates a non-default language pack.
func (m *Manager) UnloadPack(ctx context.Context, code string) error {
	if code == DefaultLang {
		return fmt.Errorf("cannot deactivate default language %s", DefaultLang)
	}
	m.mu.Lock()
	if info, ok := m.langs[code]; ok {
		info.Active = false
	}
	delete(m.catalogs, code)
	m.mu.Unlock()

	if hasTable, _ := schema.HasTable(ctx, "res_lang"); hasTable {
		_, _ = db.Exec(ctx, `UPDATE res_lang SET active = false, updated_at = NOW() WHERE code = ?`, code)
	}
	return nil
}

func (m *Manager) loadCatalogFiles(code string) error {
	m.mu.RLock()
	baseDir := m.baseDir
	addonsPaths := append([]string(nil), m.addonsPaths...)
	inline := m.inlineExtras[code]
	m.mu.RUnlock()

	merged := make(map[string]string)
	var meta *PackFile
	foundAny := false

	// 1. Load core pack: <baseDir>/<code>.json
	corePath := filepath.Join(baseDir, code+".json")
	if raw, err := os.ReadFile(corePath); err == nil {
		var pack PackFile
		if err := json.Unmarshal(raw, &pack); err != nil {
			return fmt.Errorf("parse %s: %w", corePath, err)
		}
		foundAny = true
		meta = &pack
		for k, v := range pack.Messages {
			merged[k] = v
		}
	}

	// 2. Load per-addon packs: <addonsPath>/<addon>/i18n/<code>.json (Odoo convention)
	for _, root := range addonsPaths {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			addonPackPath := filepath.Join(root, entry.Name(), "i18n", code+".json")
			raw, err := os.ReadFile(addonPackPath)
			if err != nil {
				continue
			}
			var pack PackFile
			if err := json.Unmarshal(raw, &pack); err != nil {
				return fmt.Errorf("parse %s: %w", addonPackPath, err)
			}
			foundAny = true
			for k, v := range pack.Messages {
				merged[k] = v
			}
		}
	}

	// 3. Merge inline manifest.json translations.
	for k, v := range inline {
		foundAny = true
		merged[k] = v
	}

	if !foundAny {
		return fmt.Errorf("language pack %q not found in %s", code, baseDir)
	}

	m.mu.Lock()
	m.catalogs[code] = merged
	info, ok := m.langs[code]
	if !ok {
		info = &LangInfo{Code: code, Name: code, NativeName: code, Direction: "ltr"}
		m.langs[code] = info
	}
	if meta != nil {
		if meta.Name != "" {
			info.Name = meta.Name
		}
		if meta.NativeName != "" {
			info.NativeName = meta.NativeName
		}
		if meta.Direction != "" {
			info.Direction = meta.Direction
		}
	}
	info.TermCount = len(merged)
	m.mu.Unlock()
	return nil
}

// ListLanguages returns all known languages with en_US first.
func (m *Manager) ListLanguages() []LangInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]LangInfo, 0, len(m.langs))
	for _, info := range m.langs {
		out = append(out, *info)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDefault != out[j].IsDefault {
			return out[i].IsDefault
		}
		return out[i].Code < out[j].Code
	})
	return out
}

// Translate translates an English canonical string into the target language if its pack is active.
func (m *Manager) Translate(lang, text string) string {
	if text == "" || lang == "" || lang == DefaultLang {
		return text
	}
	m.mu.RLock()
	cat := m.catalogs[lang]
	m.mu.RUnlock()
	if len(cat) == 0 {
		return text
	}
	if translated, ok := cat[text]; ok && translated != "" {
		return translated
	}
	return text
}

// Messages returns a copy of all loaded translations for a language (empty map for en_US).
func (m *Manager) Messages(lang string) map[string]string {
	if lang == "" || lang == DefaultLang {
		return map[string]string{}
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	src := m.catalogs[lang]
	out := make(map[string]string, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}
