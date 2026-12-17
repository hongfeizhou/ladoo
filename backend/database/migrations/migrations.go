package migrations

import (
	"go.laravel.com/db"
	"go.laravel.com/workflow"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_01_000000_create_workflow_tables", Run: workflow.CreateTables},
	{Name: "2026_12_01_000001_create_odoo_kernel_tables", Run: createOdooKernelTables},
	{Name: "2026_12_17_000002_add_module_source_and_tags", Run: addModuleSourceAndTags},
	{Name: "2026_12_17_000003_create_crm_and_sale_tables", Run: createCRMAndSaleTables},
	{Name: "2026_12_17_000004_create_res_lang_table", Run: createResLangTable},
}
