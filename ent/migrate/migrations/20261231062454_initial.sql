-- Create "providers" table
CREATE TABLE IF NOT EXISTS "providers" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "name" character varying NOT NULL,
  "slug" character varying NOT NULL,
  "active" boolean NOT NULL DEFAULT true,
  PRIMARY KEY ("id")
);
-- Create index "providers_slug_key" to table: "providers"
CREATE UNIQUE INDEX IF NOT EXISTS "providers_slug_key" ON "providers" ("slug");
-- Create "users" table
CREATE TABLE IF NOT EXISTS "users" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "first_name" character varying NOT NULL,
  "last_name" character varying NOT NULL,
  "dob" date NULL,
  "phone_number" character varying NULL,
  "email" character varying NOT NULL,
  "email_verified" boolean NOT NULL DEFAULT false,
  "identity_verified" boolean NOT NULL DEFAULT false,
  "active" boolean NOT NULL DEFAULT true,
  PRIMARY KEY ("id")
);
-- Create index "users_email_key" to table: "users"
CREATE UNIQUE INDEX IF NOT EXISTS "users_email_key" ON "users" ("email");
-- Create index "users_phone_number_key" to table: "users"
CREATE UNIQUE INDEX IF NOT EXISTS "users_phone_number_key" ON "users" ("phone_number");
-- Create "services" table
CREATE TABLE IF NOT EXISTS "services" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "identifier" character varying NOT NULL,
  "name" character varying NOT NULL,
  "provider" character varying NULL DEFAULT '',
  "disabled" boolean NOT NULL DEFAULT false,
  PRIMARY KEY ("id")
);
-- Create index "services_identifier_key" to table: "services"
CREATE UNIQUE INDEX IF NOT EXISTS "services_identifier_key" ON "services" ("identifier");
-- Create "agents" table
CREATE TABLE IF NOT EXISTS "agents" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "is_active" boolean NOT NULL DEFAULT true,
  "user_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "agents_users_agent_profile" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "agents_user_id_key" to table: "agents"
CREATE UNIQUE INDEX IF NOT EXISTS "agents_user_id_key" ON "agents" ("user_id");
-- Create "properties" table
CREATE TABLE IF NOT EXISTS "properties" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "name" character varying NOT NULL,
  "address" text NOT NULL,
  "street" character varying NULL,
  "lga" character varying NULL,
  "country" character varying NULL,
  "geolocation" character varying NULL,
  "land_size" numeric(12,2) NULL,
  "land_size_unit" character varying NULL,
  "description" text NULL,
  PRIMARY KEY ("id")
);
-- Create "agent_commission_rules" table
CREATE TABLE IF NOT EXISTS "agent_commission_rules" (
  "id" uuid NOT NULL,
  "calculation_method" character varying NOT NULL,
  "amount" numeric(12,2) NOT NULL,
  "commission_trigger" character varying NOT NULL,
  "percentage_basis" character varying NULL,
  "currency" character varying NOT NULL DEFAULT 'NGN',
  "effective_from" date NOT NULL,
  "effective_to" date NULL,
  "is_active" boolean NOT NULL DEFAULT true,
  "created_at" timestamptz NOT NULL,
  "agent_id" uuid NOT NULL,
  "property_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "agent_commission_rules_agents_commission_rules" FOREIGN KEY ("agent_id") REFERENCES "agents" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "agent_commission_rules_properties_commission_rules" FOREIGN KEY ("property_id") REFERENCES "properties" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "structures" table
CREATE TABLE IF NOT EXISTS "structures" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "name" character varying NOT NULL,
  "structure_type" character varying NOT NULL,
  "floors" bigint NOT NULL DEFAULT 1,
  "description" text NULL,
  "property_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "structures_properties_structures" FOREIGN KEY ("property_id") REFERENCES "properties" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "units" table
CREATE TABLE IF NOT EXISTS "units" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "name" character varying NOT NULL,
  "unit_type" character varying NOT NULL,
  "bedrooms" bigint NOT NULL DEFAULT 0,
  "bathrooms" bigint NOT NULL DEFAULT 0,
  "floor_number" bigint NOT NULL DEFAULT 0,
  "size" numeric(12,2) NULL,
  "description" text NULL,
  "availability" character varying NOT NULL DEFAULT 'Vacant',
  "structure_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "units_structures_units" FOREIGN KEY ("structure_id") REFERENCES "structures" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "leases" table
CREATE TABLE IF NOT EXISTS "leases" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "entry_date" date NULL,
  "start_date" date NOT NULL,
  "end_date" date NOT NULL,
  "termination_date" date NULL,
  "active" boolean NOT NULL DEFAULT true,
  "agent_id" uuid NULL,
  "property_id" uuid NOT NULL,
  "unit_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "leases_agents_leases" FOREIGN KEY ("agent_id") REFERENCES "agents" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "leases_properties_leases" FOREIGN KEY ("property_id") REFERENCES "properties" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "leases_units_leases" FOREIGN KEY ("unit_id") REFERENCES "units" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "leases_users_leases" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "commission_records" table
CREATE TABLE IF NOT EXISTS "commission_records" (
  "id" uuid NOT NULL,
  "payment_id" uuid NULL,
  "amount" numeric(12,2) NOT NULL,
  "status" character varying NOT NULL DEFAULT 'PENDING',
  "earned_at" timestamptz NOT NULL,
  "paid_at" timestamptz NULL,
  "agent_id" uuid NOT NULL,
  "commission_rule_id" uuid NOT NULL,
  "lease_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "commission_records_agent_commission_rules_commission_records" FOREIGN KEY ("commission_rule_id") REFERENCES "agent_commission_rules" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "commission_records_agents_commission_records" FOREIGN KEY ("agent_id") REFERENCES "agents" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "commission_records_leases_commission_records" FOREIGN KEY ("lease_id") REFERENCES "leases" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "hosted_session_templates" table
CREATE TABLE IF NOT EXISTS "hosted_session_templates" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "name" character varying NOT NULL,
  "provider" character varying NOT NULL,
  "template_id" character varying NOT NULL,
  "description" character varying NULL,
  "is_default" boolean NOT NULL DEFAULT false,
  "active" boolean NOT NULL DEFAULT true,
  "metadata" jsonb NULL,
  PRIMARY KEY ("id")
);
-- Create index "hostedsessiontemplate_provider_is_default" to table: "hosted_session_templates"
CREATE INDEX IF NOT EXISTS "hostedsessiontemplate_provider_is_default" ON "hosted_session_templates" ("provider", "is_default");
-- Create index "hostedsessiontemplate_provider_template_id" to table: "hosted_session_templates"
CREATE UNIQUE INDEX IF NOT EXISTS "hostedsessiontemplate_provider_template_id" ON "hosted_session_templates" ("provider", "template_id");
-- Create "hosted_sessions" table
CREATE TABLE IF NOT EXISTS "hosted_sessions" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "provider" character varying NOT NULL,
  "session_id" character varying NOT NULL,
  "session_token" character varying NULL,
  "verification_url" character varying NOT NULL,
  "vendor_data" character varying NULL,
  "status" character varying NOT NULL DEFAULT 'Created',
  "decision" character varying NULL,
  "reason" character varying NULL,
  "risk_score" double precision NULL,
  "expires_at" timestamptz NULL,
  "verified_at" timestamptz NULL,
  "declined_at" timestamptz NULL,
  "template_id" uuid NULL,
  "user_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "hosted_sessions_hosted_session_templates_hosted_sessions" FOREIGN KEY ("template_id") REFERENCES "hosted_session_templates" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "hosted_sessions_users_hosted_sessions" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "hosted_sessions_session_id_key" to table: "hosted_sessions"
CREATE UNIQUE INDEX IF NOT EXISTS "hosted_sessions_session_id_key" ON "hosted_sessions" ("session_id");
-- Create index "hostedsession_provider_status" to table: "hosted_sessions"
CREATE INDEX IF NOT EXISTS "hostedsession_provider_status" ON "hosted_sessions" ("provider", "status");
-- Create index "hostedsession_session_id" to table: "hosted_sessions"
CREATE UNIQUE INDEX IF NOT EXISTS "hostedsession_session_id" ON "hosted_sessions" ("session_id");
-- Create index "hostedsession_user_id_status" to table: "hosted_sessions"
CREATE INDEX IF NOT EXISTS "hostedsession_user_id_status" ON "hosted_sessions" ("user_id", "status");
-- Create "fee_types" table
CREATE TABLE IF NOT EXISTS "fee_types" (
  "id" uuid NOT NULL,
  "name" character varying NOT NULL,
  "code" character varying NOT NULL,
  "category" character varying NOT NULL,
  "description" text NULL,
  "is_active" boolean NOT NULL DEFAULT true,
  PRIMARY KEY ("id")
);
-- Create index "fee_types_code_key" to table: "fee_types"
CREATE UNIQUE INDEX IF NOT EXISTS "fee_types_code_key" ON "fee_types" ("code");
-- Create "property_fee_rules" table
CREATE TABLE IF NOT EXISTS "property_fee_rules" (
  "id" uuid NOT NULL,
  "amount" numeric(12,2) NOT NULL,
  "currency" character varying NOT NULL DEFAULT 'NGN',
  "calculation_method" character varying NOT NULL,
  "billing_frequency" character varying NOT NULL,
  "application_basis" character varying NOT NULL,
  "effective_from" date NOT NULL,
  "effective_to" date NULL,
  "is_active" boolean NOT NULL DEFAULT true,
  "created_at" timestamptz NOT NULL,
  "fee_type_id" uuid NOT NULL,
  "property_id" uuid NOT NULL,
  "structure_id" uuid NULL,
  "unit_id" uuid NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "property_fee_rules_fee_types_fee_rules" FOREIGN KEY ("fee_type_id") REFERENCES "fee_types" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "property_fee_rules_properties_fee_rules" FOREIGN KEY ("property_id") REFERENCES "properties" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "property_fee_rules_structures_fee_rules" FOREIGN KEY ("structure_id") REFERENCES "structures" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "property_fee_rules_units_fee_rules" FOREIGN KEY ("unit_id") REFERENCES "units" ("id") ON UPDATE NO ACTION ON DELETE SET NULL
);
-- Create "property_managers" table
CREATE TABLE IF NOT EXISTS "property_managers" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "role" character varying NOT NULL,
  "property_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "property_managers_properties_managers" FOREIGN KEY ("property_id") REFERENCES "properties" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "property_managers_users_property_managers" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "propertymanager_user_id_property_id_role" to table: "property_managers"
CREATE UNIQUE INDEX IF NOT EXISTS "propertymanager_user_id_property_id_role" ON "property_managers" ("user_id", "property_id", "role");
-- Create "unit_pricing" table
CREATE TABLE IF NOT EXISTS "unit_pricing" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "amount" numeric(12,2) NOT NULL,
  "currency" character varying NOT NULL DEFAULT 'NGN',
  "billing_frequency" character varying NOT NULL,
  "effective_from" date NOT NULL,
  "effective_to" date NULL,
  "is_active" boolean NOT NULL DEFAULT true,
  "unit_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "unit_pricing_units_pricing" FOREIGN KEY ("unit_id") REFERENCES "units" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create "user_identities" table
CREATE TABLE IF NOT EXISTS "user_identities" (
  "id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "provider" character varying NOT NULL,
  "first_name" character varying NULL,
  "last_name" character varying NULL,
  "dob" date NULL,
  "gender" character varying NULL,
  "nationality" character varying NULL,
  "document_type" character varying NULL,
  "document_number" character varying NULL,
  "document_country" character varying NULL,
  "document_expiration" date NULL,
  "address" character varying NULL,
  "is_verified" boolean NOT NULL DEFAULT false,
  "verified_at" timestamptz NULL,
  "raw_data" jsonb NULL,
  "hosted_session_id" uuid NULL,
  "user_id" uuid NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "user_identities_hosted_sessions_identities" FOREIGN KEY ("hosted_session_id") REFERENCES "hosted_sessions" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
  CONSTRAINT "user_identities_users_identities" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
-- Create index "useridentity_document_type_document_number" to table: "user_identities"
CREATE INDEX IF NOT EXISTS "useridentity_document_type_document_number" ON "user_identities" ("document_type", "document_number");
-- Create index "useridentity_user_id" to table: "user_identities"
CREATE INDEX IF NOT EXISTS "useridentity_user_id" ON "user_identities" ("user_id");
