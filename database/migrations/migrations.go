package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_04_000001_create_properties_table", Run: createPropertiesTable},
	{Name: "2026_12_04_000002_create_units_and_rates_tables", Run: createUnitsAndRatesTables},
	{Name: "2026_12_04_000003_create_guests_and_stays_tables", Run: createGuestsAndStaysTables},
	{Name: "2026_12_04_000004_create_folios_and_payments_tables", Run: createFoliosAndPaymentsTables},
	{Name: "2026_12_04_000005_create_platform_tables", Run: createPlatformTables},
	{Name: "2026_12_04_000006_create_property_settings_and_counters", Run: createPropertySettingsAndCounters},
	{Name: "2026_12_04_000007_create_staff_roles_and_groups_tables", Run: createStaffRolesAndGroupsTables},
	{Name: "2026_12_04_000008_create_catalogues_tables", Run: createCataloguesTables},
	{Name: "2026_12_04_000009_create_two_factor_and_device_tables", Run: createTwoFactorAndDeviceTables},
	{Name: "2026_12_04_000010_grant_night_audit_permission", Run: grantNightAuditPermission},
	{Name: "2026_12_04_000011_backfill_home_property_owners", Run: backfillHomePropertyOwners},
	{Name: "2026_12_04_000012_grant_phase_2_permissions", Run: grantPhase2Permissions},
	{Name: "2026_12_04_000013_expand_units_and_blocks", Run: expandUnitsAndBlocks},
	{Name: "2026_12_04_000014_expand_rates_and_discounts", Run: expandRatesAndDiscounts},
	{Name: "2026_12_04_000015_expand_guests_and_identity_documents", Run: expandGuestsAndIdentityDocuments},
	{Name: "2026_12_04_000016_expand_reservations_and_sources", Run: expandReservationsAndSources},
	{Name: "2026_12_04_000017_expand_folios_and_sequences", Run: expandFoliosAndSequences},
	{Name: "2026_12_04_000018_expand_payments_and_curlec", Run: expandPaymentsAndCurlec},
	{Name: "2026_12_04_000019_create_business_dates_and_night_audits", Run: createBusinessDatesAndNightAudits},
	{Name: "2026_12_04_000020_create_gateway_refunds", Run: createGatewayRefunds},
	{Name: "2026_12_04_000021_expand_night_audit_and_statistics", Run: expandNightAuditAndStatistics},
	{Name: "2026_12_04_000022_grant_phase_3a_permissions", Run: grantPhase3aPermissions},
	{Name: "2026_12_04_000023_create_cleaning_tasks_table", Run: createCleaningTasksTable},
	{Name: "2026_12_04_000024_create_notifications_and_mail_logs_tables", Run: createNotificationsAndMailLogsTables},
	{Name: "2026_12_04_000025_create_registration_cards_tables", Run: createRegistrationCardsTables},
}
