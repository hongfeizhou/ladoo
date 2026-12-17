package module

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/odoo"
	"app/odoo/registry"
)

type ModuleState string

const (
	StateUninstalled ModuleState = "uninstalled"
	StateInstalled   ModuleState = "installed"
	StateToUpgrade   ModuleState = "to_upgrade"
)

type ModuleInfo struct {
	odoo.Manifest
	State       ModuleState `json:"state"`
	InstalledAt *time.Time  `json:"installed_at,omitempty"`
	ModelCount  int         `json:"model_count"`
	ViewCount   int         `json:"view_count"`
	MenuCount   int         `json:"menu_count"`
}

type Manager struct {
	mu                    sync.RWMutex
	addons                map[string]odoo.Addon
	states                map[string]ModuleState
	addonsPaths           []string
	registry              *registry.Registry
	translator            func(lang, text string) string
	inlineTranslationSink func(lang string, msgs map[string]string)
}

func (m *Manager) SetTranslator(fn func(lang, text string) string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.translator = fn
}

func (m *Manager) SetInlineTranslationSink(fn func(lang string, msgs map[string]string)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.inlineTranslationSink = fn
}

func NewManager(reg *registry.Registry) *Manager {
	return &Manager{
		addons:   make(map[string]odoo.Addon),
		states:   make(map[string]ModuleState),
		registry: reg,
	}
}

// ConfigurePaths sets the disk directories scanned for declarative manifest.json addons
// (analogous to Odoo's addons_path configuration) and loads them immediately.
func (m *Manager) ConfigurePaths(paths []string) error {
	m.mu.Lock()
	m.addonsPaths = append([]string(nil), paths...)
	m.mu.Unlock()
	return m.ScanPaths()
}

// ScanPaths scans configured addonsPaths for declarative manifest.json third-party addons.
func (m *Manager) ScanPaths() error {
	m.mu.RLock()
	paths := append([]string(nil), m.addonsPaths...)
	m.mu.RUnlock()

	for _, dir := range paths {
		loaded, err := LoadDeclarativeDir(dir)
		if err != nil {
			return fmt.Errorf("scan addons path %q: %w", dir, err)
		}
		for _, addon := range loaded {
			m.Register(addon)
		}
	}
	return nil
}

// ReloadFromPaths rescans configured LADOO_ADDONS_PATHS directories and syncs with PostgreSQL
// (mirrors Odoo's "Update Apps List" action).
func (m *Manager) ReloadFromPaths(ctx context.Context) error {
	if err := m.ScanPaths(); err != nil {
		return err
	}
	return m.SyncFromDB(ctx)
}

func (m *Manager) Register(addon odoo.Addon) {
	if addon == nil {
		return
	}
	manifest := addon.Manifest()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.addons[manifest.Name] = addon
	if _, exists := m.states[manifest.Name]; !exists {
		if manifest.AutoInstall {
			m.states[manifest.Name] = StateInstalled
		} else {
			m.states[manifest.Name] = StateUninstalled
		}
	}
	sink := m.inlineTranslationSink
	if sink != nil {
		if da, ok := addon.(*DeclarativeAddon); ok {
			for lang, msgs := range da.InlineTranslations() {
				sink(lang, msgs)
			}
		}
	}
}

func (m *Manager) SyncFromDB(ctx context.Context) error {
	hasTable, err := schema.HasTable(ctx, "ir_module_module")
	if err != nil || !hasTable {
		return m.RebuildRegistry()
	}

	type row struct {
		Name  string `db:"name"`
		State string `db:"state"`
	}
	rows, _ := db.Select[row](ctx, `SELECT name, state FROM ir_module_module WHERE deleted_at IS NULL`)

	m.mu.Lock()
	for _, r := range rows {
		if _, exists := m.addons[r.Name]; exists {
			m.states[r.Name] = ModuleState(r.State)
		}
	}

	hasMetaCols, _ := schema.HasColumns(ctx, "ir_module_module", "source", "tags")

	for name, addon := range m.addons {
		manifest := normalizeManifest(addon.Manifest())
		state := m.states[name]
		if state == "" {
			state = StateUninstalled
			if manifest.AutoInstall {
				state = StateInstalled
			}
			m.states[name] = state
		}
		depsJSON, _ := json.Marshal(manifest.Depends)
		if hasMetaCols {
			tagsJSON, _ := json.Marshal(manifest.Tags)
			_, _ = db.Exec(ctx, `
				INSERT INTO ir_module_module (name, title, version, category, source, tags, summary, description, author, depends, application, auto_install, icon, color, state, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?::jsonb, ?, ?, ?, ?::jsonb, ?, ?, ?, ?, ?, NOW(), NOW())
				ON CONFLICT (name) DO UPDATE SET
					title = EXCLUDED.title,
					version = EXCLUDED.version,
					category = EXCLUDED.category,
					source = EXCLUDED.source,
					tags = EXCLUDED.tags,
					summary = EXCLUDED.summary,
					description = EXCLUDED.description,
					author = EXCLUDED.author,
					depends = EXCLUDED.depends,
					application = EXCLUDED.application,
					auto_install = EXCLUDED.auto_install,
					icon = EXCLUDED.icon,
					color = EXCLUDED.color,
					updated_at = NOW()
			`, manifest.Name, manifest.Title, manifest.Version, manifest.Category, manifest.Source, string(tagsJSON),
				manifest.Summary, manifest.Description, manifest.Author, string(depsJSON), manifest.Application,
				manifest.AutoInstall, manifest.Icon, manifest.Color, string(state))
		} else {
			_, _ = db.Exec(ctx, `
				INSERT INTO ir_module_module (name, title, version, category, summary, description, author, depends, application, auto_install, icon, color, state, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?, ?, ?, ?, ?, NOW(), NOW())
				ON CONFLICT (name) DO UPDATE SET
					title = EXCLUDED.title,
					version = EXCLUDED.version,
					category = EXCLUDED.category,
					summary = EXCLUDED.summary,
					description = EXCLUDED.description,
					author = EXCLUDED.author,
					depends = EXCLUDED.depends,
					application = EXCLUDED.application,
					auto_install = EXCLUDED.auto_install,
					icon = EXCLUDED.icon,
					color = EXCLUDED.color,
					updated_at = NOW()
			`, manifest.Name, manifest.Title, manifest.Version, manifest.Category, manifest.Summary,
				manifest.Description, manifest.Author, string(depsJSON), manifest.Application,
				manifest.AutoInstall, manifest.Icon, manifest.Color, string(state))
		}
	}
	m.mu.Unlock()

	return m.RebuildRegistry()
}

func (m *Manager) ResolveOrder(targets []string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	needed := make(map[string]bool)
	var expand func(name string) error
	expand = func(name string) error {
		if needed[name] {
			return nil
		}
		addon, ok := m.addons[name]
		if !ok {
			return fmt.Errorf("missing dependency module %q", name)
		}
		needed[name] = true
		for _, dep := range addon.Manifest().Depends {
			if err := expand(dep); err != nil {
				return err
			}
		}
		return nil
	}
	for _, t := range targets {
		if err := expand(t); err != nil {
			return nil, err
		}
	}

	inDegree := make(map[string]int, len(needed))
	dependents := make(map[string][]string, len(needed))
	for name := range needed {
		inDegree[name] = 0
	}
	for name := range needed {
		for _, dep := range m.addons[name].Manifest().Depends {
			dependents[dep] = append(dependents[dep], name)
			inDegree[name]++
		}
	}

	var queue []string
	for name, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, name)
		}
	}
	sort.Strings(queue)

	var order []string
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		order = append(order, curr)

		nexts := dependents[curr]
		sort.Strings(nexts)
		for _, next := range nexts {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	if len(order) != len(needed) {
		return nil, fmt.Errorf("circular dependency detected among modules: %s", strings.Join(targets, ", "))
	}
	return order, nil
}

func (m *Manager) RebuildRegistry() error {
	m.mu.RLock()
	var installed []string
	for name, state := range m.states {
		if state == StateInstalled || state == StateToUpgrade {
			installed = append(installed, name)
		}
	}
	m.mu.RUnlock()

	if len(installed) == 0 {
		m.registry.Reset()
		return nil
	}

	order, err := m.ResolveOrder(installed)
	if err != nil {
		return err
	}

	m.registry.Reset()
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, name := range order {
		addon := m.addons[name]
		for _, model := range addon.Models() {
			if model.Module == "" {
				model.Module = name
			}
			m.registry.RegisterModel(model)
		}
		for _, view := range addon.Views() {
			if view.Module == "" {
				view.Module = name
			}
			m.registry.RegisterView(view)
		}
		for _, act := range addon.Actions() {
			if act.Module == "" {
				act.Module = name
			}
			m.registry.RegisterAction(act)
		}
		for _, menu := range addon.Menus() {
			if menu.Module == "" {
				menu.Module = name
			}
			m.registry.RegisterMenu(menu)
		}
		for _, acl := range addon.AccessRules() {
			if acl.Module == "" {
				acl.Module = name
			}
			m.registry.RegisterAccessRule(acl)
		}
		for _, rule := range addon.RecordRules() {
			if rule.Module == "" {
				rule.Module = name
			}
			m.registry.RegisterRecordRule(rule)
		}
	}

	return nil
}

func (m *Manager) Install(ctx context.Context, env *odoo.Env, name string) ([]string, error) {
	order, err := m.ResolveOrder([]string{name})
	if err != nil {
		return nil, err
	}

	hasModTable, _ := schema.HasTable(ctx, "ir_module_module")

	var newlyInstalled []string
	m.mu.Lock()
	for _, modName := range order {
		if m.states[modName] != StateInstalled {
			m.states[modName] = StateInstalled
			newlyInstalled = append(newlyInstalled, modName)
			if hasModTable {
				_, _ = db.Exec(ctx,
					`UPDATE ir_module_module SET state = 'installed', installed_at = NOW(), updated_at = NOW() WHERE name = ?`,
					modName,
				)
			}
		}
	}
	m.mu.Unlock()

	if err := m.RebuildRegistry(); err != nil {
		return nil, err
	}

	for _, modName := range order {
		addon := m.addons[modName]
		m.persistAddonMetadata(ctx, addon)
		if err := addon.SeedData(ctx, env); err != nil {
			return newlyInstalled, fmt.Errorf("seed module %q failed: %w", modName, err)
		}
	}

	return newlyInstalled, nil
}

func (m *Manager) Upgrade(ctx context.Context, env *odoo.Env, name string) error {
	m.mu.RLock()
	addon, ok := m.addons[name]
	state := m.states[name]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("module %q not found", name)
	}
	if state != StateInstalled {
		return fmt.Errorf("module %q is not installed", name)
	}
	if err := m.RebuildRegistry(); err != nil {
		return err
	}
	m.persistAddonMetadata(ctx, addon)
	return addon.SeedData(ctx, env)
}

func (m *Manager) Uninstall(ctx context.Context, name string) error {
	if name == "base" {
		return fmt.Errorf("core module 'base' cannot be uninstalled")
	}

	m.mu.Lock()
	if _, ok := m.addons[name]; !ok {
		m.mu.Unlock()
		return fmt.Errorf("module %q not found", name)
	}
	var blockers []string
	for otherName, otherAddon := range m.addons {
		if otherName == name || m.states[otherName] != StateInstalled {
			continue
		}
		for _, dep := range otherAddon.Manifest().Depends {
			if dep == name {
				blockers = append(blockers, otherName)
			}
		}
	}
	if len(blockers) > 0 {
		m.mu.Unlock()
		return fmt.Errorf("cannot uninstall %q: required by installed modules %s", name, strings.Join(blockers, ", "))
	}

	m.states[name] = StateUninstalled
	if ok, _ := schema.HasTable(ctx, "ir_module_module"); ok {
		_, _ = db.Exec(ctx,
			`UPDATE ir_module_module SET state = 'uninstalled', updated_at = NOW() WHERE name = ?`,
			name,
		)
	}
	m.mu.Unlock()

	return m.RebuildRegistry()
}

func (m *Manager) ListModules() []ModuleInfo {
	return m.ListModulesForLang("en_US")
}

func (m *Manager) ListModulesForLang(lang string) []ModuleInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tr := func(s string) string {
		if m.translator == nil || lang == "" || lang == "en_US" || s == "" {
			return s
		}
		return m.translator(lang, s)
	}

	list := make([]ModuleInfo, 0, len(m.addons))
	for name, addon := range m.addons {
		manifest := normalizeManifest(addon.Manifest())
		manifest.Title = tr(manifest.Title)
		manifest.Summary = tr(manifest.Summary)
		manifest.Category = tr(manifest.Category)
		list = append(list, ModuleInfo{
			Manifest:   manifest,
			State:      m.states[name],
			ModelCount: len(addon.Models()),
			ViewCount:  len(addon.Views()),
			MenuCount:  len(addon.Menus()),
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Name == "base" {
			return true
		}
		if list[j].Name == "base" {
			return false
		}
		if list[i].Source != list[j].Source {
			return list[i].Source == "official"
		}
		return list[i].Name < list[j].Name
	})
	return list
}

func normalizeManifest(m odoo.Manifest) odoo.Manifest {
	if m.Source == "" {
		m.Source = "official"
	}
	if m.Tags == nil {
		m.Tags = []string{}
	}
	return m
}

func (m *Manager) persistAddonMetadata(ctx context.Context, addon odoo.Addon) {
	if ok, _ := schema.HasTable(ctx, "ir_model"); !ok {
		return
	}
	modName := addon.Manifest().Name

	for _, spec := range addon.Models() {
		workflowJSON, _ := json.Marshal(spec.Workflow)
		_, _ = db.Exec(ctx, `
			INSERT INTO ir_model (model, table_name, name, module, rec_name, default_order, multi_company, state_field, workflow, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, NOW(), NOW())
			ON CONFLICT (model) DO UPDATE SET
				name = EXCLUDED.name,
				rec_name = EXCLUDED.rec_name,
				default_order = EXCLUDED.default_order,
				multi_company = EXCLUDED.multi_company,
				state_field = EXCLUDED.state_field,
				workflow = EXCLUDED.workflow,
				updated_at = NOW()
		`, spec.Name, spec.TableName, spec.Description, modName, spec.RecName, spec.Order,
			spec.MultiCompany, spec.StateField, string(workflowJSON))

		for _, f := range spec.Fields {
			selJSON, _ := json.Marshal(f.Selection)
			grpJSON, _ := json.Marshal(f.Groups)
			_, _ = db.Exec(ctx, `
				INSERT INTO ir_model_fields (model, name, field_description, ttype, required, readonly, store, relation, selection, groups, widget, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?::jsonb, ?, NOW(), NOW())
				ON CONFLICT (model, name) DO UPDATE SET
					field_description = EXCLUDED.field_description,
					ttype = EXCLUDED.ttype,
					required = EXCLUDED.required,
					readonly = EXCLUDED.readonly,
					relation = EXCLUDED.relation,
					selection = EXCLUDED.selection,
					groups = EXCLUDED.groups,
					widget = EXCLUDED.widget,
					updated_at = NOW()
			`, spec.Name, f.Name, f.Label, string(f.Type), f.Required, f.Readonly, f.Store,
				f.Relation, string(selJSON), string(grpJSON), f.Widget)
		}
	}

	if ok, _ := schema.HasTable(ctx, "ir_ui_view"); ok {
		for _, v := range addon.Views() {
			archJSON, _ := json.Marshal(v.Arch)
			_, _ = db.Exec(ctx, `
				INSERT INTO ir_ui_view (xml_id, name, model, view_type, priority, inherit_id, module, arch, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?::jsonb, NOW(), NOW())
				ON CONFLICT (xml_id) DO UPDATE SET
					name = EXCLUDED.name,
					arch = EXCLUDED.arch,
					priority = EXCLUDED.priority,
					updated_at = NOW()
			`, v.XMLID, v.Name, v.Model, string(v.Type), v.Priority, v.InheritID, modName, string(archJSON))
		}
	}

	if ok, _ := schema.HasTable(ctx, "ir_model_access"); ok {
		for _, acl := range addon.AccessRules() {
			_, _ = db.Exec(ctx, `
				INSERT INTO ir_model_access (xml_id, name, model, group_xml_id, perm_read, perm_write, perm_create, perm_unlink, module, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
				ON CONFLICT (xml_id) DO UPDATE SET
					perm_read = EXCLUDED.perm_read,
					perm_write = EXCLUDED.perm_write,
					perm_create = EXCLUDED.perm_create,
					perm_unlink = EXCLUDED.perm_unlink,
					updated_at = NOW()
			`, acl.XMLID, acl.Name, acl.Model, acl.GroupXMLID, acl.PermRead, acl.PermWrite, acl.PermCreate, acl.PermUnlink, modName)
		}
	}

	if ok, _ := schema.HasTable(ctx, "ir_rule"); ok {
		for _, r := range addon.RecordRules() {
			domJSON, _ := json.Marshal(r.DomainForce)
			_, _ = db.Exec(ctx, `
				INSERT INTO ir_rule (xml_id, name, model, group_xml_id, global, domain_force, perm_read, perm_write, perm_create, perm_unlink, module, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?::jsonb, ?, ?, ?, ?, ?, NOW(), NOW())
				ON CONFLICT (xml_id) DO UPDATE SET
					domain_force = EXCLUDED.domain_force,
					global = EXCLUDED.global,
					perm_read = EXCLUDED.perm_read,
					perm_write = EXCLUDED.perm_write,
					perm_create = EXCLUDED.perm_create,
					perm_unlink = EXCLUDED.perm_unlink,
					updated_at = NOW()
			`, r.XMLID, r.Name, r.Model, r.GroupXMLID, r.Global, string(domJSON), r.PermRead, r.PermWrite, r.PermCreate, r.PermUnlink, modName)
		}
	}
}
