import { useSessionStore } from '@/stores/session'

// Default English (en_US) UI strings. When a language pack (e.g. zh_CN, ja_JP)
// is loaded from the backend, session.translations overrides these keys dynamically.
const EN_DEFAULTS: Record<string, string> = {
  'ui.apps': 'Apps',
  'ui.studio': 'Studio',
  'ui.new': 'New',
  'ui.save': 'Save',
  'ui.saving': 'Saving...',
  'ui.back': 'Back',
  'ui.delete': 'Delete',
  'ui.search_placeholder': 'Search...',
  'ui.records': 'records',
  'ui.sign_out': 'Log out',
  'ui.multi_company_scope': 'Multi-Company Scope (ir.rule)',
  'ui.multi_company_hint': 'Check to view; click name to set active company',
  'ui.language_packs': 'Language Packs (Odoo i18n)',
  'ui.language_hint': 'English default; click to load & switch pack',
  'ui.loaded': 'Loaded',
  'ui.load_pack': 'Load Pack',
  'ui.loading': 'Loading...',
  'ui.active': 'Active',
  'ui.live_kernel': 'Laravel Go + PG',
  'ui.demo_kernel': 'Demo Kernel',
  'ui.superuser': 'Superuser',
  'ui.standard_user': 'Standard User',
  'ui.selected_count': 'selected',
  'ui.delete_selected': 'Delete Selected',
  'ui.empty_records': 'No records found. Click "New" to create the first record.',
  'ui.yes': 'Yes',
  'ui.no': 'No',
  'ui.enabled': 'Enabled',
  'ui.disabled': 'Disabled',
  'ui.drop_here': 'Drop cards here',
  'ui.quick_create': 'Quick create in this stage',
  'ui.chatter_title': 'Chatter & Activity Log',
  'ui.chatter_placeholder': 'Log an internal note...',
  'ui.send_note': 'Log Note',
  'ui.chatter_empty': 'No messages yet. Stage changes and workflow actions will appear here.',
  'ui.durable_workflow': 'Durable Workflow Approval',
  'ui.start_approval': 'Start Approval',
  'ui.approve': 'Approve',
  'ui.reject': 'Reject',
  'ui.add_line': 'Add a Line',
  'ui.select_product': '-- Select a product --',
  'ui.apps_title': 'Apps & Module Manager',
  'ui.apps_subtitle': 'Official addons (backend/addons/) and third-party community addons (backend/extra_addons/) with hot reload',
  'ui.reload_modules': 'Update Apps List',
  'ui.all_modules': 'All',
  'ui.official_modules': 'Official',
  'ui.community_modules': 'Community',
  'ui.installed': 'Installed',
  'ui.uninstalled': 'Not Installed',
  'ui.install': 'Install',
  'ui.upgrade': 'Upgrade',
  'ui.uninstall': 'Uninstall',
}

export function useI18n() {
  const store = useSessionStore()

  function t(key: string, fallback?: string): string {
    const dict = store.translations
    if (dict && dict[key]) {
      return dict[key]
    }
    if (EN_DEFAULTS[key]) {
      return EN_DEFAULTS[key]
    }
    return fallback ?? key
  }

  return { t }
}
