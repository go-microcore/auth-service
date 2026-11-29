// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// AuthInit creates initial tables and indexes.
func AuthInit() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "auth_init",

		Migrate: func(tx *gorm.DB) error {
			// Create roles table
			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS auth_roles (
					id TEXT PRIMARY KEY,
					name TEXT NOT NULL,
					description TEXT NOT NULL,
					is_system BOOLEAN NOT NULL,
					is_service BOOLEAN NOT NULL,
					updated TIMESTAMPTZ NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT auth_roles_name_not_empty
						CHECK (length(trim(name)) > 0),

					CONSTRAINT auth_roles_description_not_empty
						CHECK (length(trim(description)) > 0)
				);
			`).Error; err != nil {
				return err
			}

			// Create rules table and indexes
			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS auth_rules (
					id BIGSERIAL PRIMARY KEY,
					role_id TEXT NOT NULL,
					service TEXT NOT NULL,
					namespace TEXT NOT NULL,
					resource TEXT NOT NULL,
					action TEXT NOT NULL,
					updated TIMESTAMPTZ NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT fk_auth_rules_role_id
						FOREIGN KEY (role_id)
						REFERENCES auth_roles(id)
						ON UPDATE CASCADE
						ON DELETE CASCADE,

					CONSTRAINT uq_auth_rules_unique_rule
						UNIQUE (role_id, service, namespace, resource, action),

					CONSTRAINT auth_rules_service_not_empty
						CHECK (length(trim(service)) > 0),

					CONSTRAINT auth_rules_namespace_not_empty
						CHECK (length(trim(namespace)) > 0),

					CONSTRAINT auth_rules_resource_not_empty
						CHECK (length(trim(resource)) > 0),

					CONSTRAINT auth_rules_action_not_empty
						CHECK (length(trim(action)) > 0)
				);

				CREATE INDEX IF NOT EXISTS idx_auth_rules_role_id
					ON auth_rules(role_id);
			`).Error; err != nil {
				return err
			}

			// Create service tokens table
			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS auth_service_tokens (
					id UUID PRIMARY KEY,
					name TEXT NOT NULL,
					roles TEXT[] NOT NULL,
					description TEXT NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT uq_auth_service_tokens_name
    					UNIQUE (name),

					CONSTRAINT auth_service_tokens_name_not_empty
						CHECK (length(trim(name)) > 0),

					CONSTRAINT auth_service_tokens_roles_not_empty
						CHECK (cardinality(roles) > 0),

					CONSTRAINT auth_service_tokens_description_not_empty
						CHECK (length(trim(description)) > 0)
				);
			`).Error; err != nil {
				return err
			}

			// Create policies table
			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS auth_policies (
					id UUID PRIMARY KEY,
					service TEXT NOT NULL,
					namespace TEXT NOT NULL,
					resource TEXT NOT NULL,
					action TEXT NOT NULL,
					access TEXT NOT NULL,
					require_mfa TEXT NOT NULL,
					token_type TEXT NOT NULL,
					updated TIMESTAMPTZ NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT uq_auth_policies_unique_policy
						UNIQUE (service, namespace, resource, action),

					CONSTRAINT auth_policies_service_not_empty
						CHECK (length(trim(service)) > 0),

					CONSTRAINT auth_policies_namespace_not_empty
						CHECK (length(trim(namespace)) > 0),

					CONSTRAINT auth_policies_resource_not_empty
						CHECK (length(trim(resource)) > 0),

					CONSTRAINT auth_policies_action_not_empty
						CHECK (length(trim(action)) > 0),

					CONSTRAINT auth_policies_access_valid
						CHECK (access IN (
							'POLICY_ACCESS_PUBLIC',
							'POLICY_ACCESS_PROTECTED'
						)),

					CONSTRAINT auth_policies_require_mfa_valid
						CHECK (require_mfa IN (
							'POLICY_REQUIRE_MFA_UNSPECIFIED',
							'POLICY_REQUIRE_MFA_YES',
							'POLICY_REQUIRE_MFA_NO'
						)),

					CONSTRAINT auth_policies_token_type_valid
						CHECK (token_type IN (
							'POLICY_TOKEN_TYPE_UNSPECIFIED',
							'POLICY_TOKEN_TYPE_ACCOUNT',
							'POLICY_TOKEN_TYPE_SERVICE',
							'POLICY_TOKEN_TYPE_ANY'
						)),

					CONSTRAINT auth_policies_policy_fields_valid
						CHECK (
							(
								access = 'POLICY_ACCESS_PUBLIC'
								AND require_mfa = 'POLICY_REQUIRE_MFA_UNSPECIFIED'
								AND token_type = 'POLICY_TOKEN_TYPE_UNSPECIFIED'
							)
							OR
							(
								access = 'POLICY_ACCESS_PROTECTED'
								AND require_mfa IN (
									'POLICY_REQUIRE_MFA_YES',
									'POLICY_REQUIRE_MFA_NO'
								)
								AND token_type IN (
									'POLICY_TOKEN_TYPE_ACCOUNT',
									'POLICY_TOKEN_TYPE_SERVICE',
									'POLICY_TOKEN_TYPE_ANY'
								)
							)
						)
				);
			`).Error; err != nil {
				return err
			}

			return nil
		},

		Rollback: func(tx *gorm.DB) error {
			// Drop tables
			if err := tx.Exec(`
				DROP TABLE IF EXISTS auth_policies;
				DROP TABLE IF EXISTS auth_service_tokens;
				DROP TABLE IF EXISTS auth_rules;
				DROP TABLE IF EXISTS auth_roles;
			`).Error; err != nil {
				return err
			}

			return nil
		},
	}
}
