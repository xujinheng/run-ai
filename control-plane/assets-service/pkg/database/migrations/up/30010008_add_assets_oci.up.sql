-- SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
-- SPDX-License-Identifier: Apache-2.0

CREATE TABLE IF NOT EXISTS assets_oci (
    asset_id uuid PRIMARY KEY,
    reference text NOT NULL,
    path text NOT NULL,
    pull_policy text,
    credential_id uuid
);
