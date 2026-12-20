-- SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
-- SPDX-License-Identifier: Apache-2.0

CREATE TABLE IF NOT EXISTS assets_oci (
    asset_id uuid PRIMARY KEY,
    reference text,
    path text,
    pull_policy text,
    credential_id uuid,
    CONSTRAINT fk_assets_oci_credential_id FOREIGN KEY (credential_id) REFERENCES assets_metadata(id)
);

CREATE INDEX IF NOT EXISTS assets_oci_by_credential_id ON assets_oci (credential_id);
