/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package oci

import (
	"fmt"
	"strings"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/controlplane/api/specset/parser"
	openapi "github.com/dsx-ai-factory/run-ai/control-plane/workloads/pkg/client/generated"
)

const (
	reference       = "reference"
	path            = "path"
	pullPolicy      = "pull-policy"
	imagePullSecret = "image-pull-secret"
	name            = "name"
)

func NewList(values []string) ([]openapi.OciInstance, error) {
	volumes := make([]openapi.OciInstance, 0, len(values))
	for _, value := range values {
		volume, err := parse(value)
		if err != nil {
			return nil, fmt.Errorf("invalid --oci: %w", err)
		}
		volumes = append(volumes, *volume)
	}
	return volumes, nil
}

func parse(value string) (*openapi.OciInstance, error) {
	keys := mapset.NewSet(reference, path, pullPolicy, imagePullSecret, name)
	attrs := parser.NewAttributeMapper(value, parser.NewLooseMapParser("OCI", keys))
	if err := attrs.Parse(); err != nil {
		return nil, err
	}
	// The loose parser allows bare flags, but every OCI attribute needs a value.
	if len(attrs.GetMap()) != strings.Count(value, ",")+1 {
		return nil, fmt.Errorf("expected unique key=value pairs in %q", value)
	}
	for key, val := range attrs.GetMap() {
		if strings.TrimSpace(val) == "" {
			return nil, fmt.Errorf("missing value for %s", key)
		}
	}
	if err := parser.CheckMandatoryFields(attrs, reference, path); err != nil {
		return nil, err
	}

	volume := &openapi.OciInstance{}
	volume.SetReference(*attrs.Get(reference))
	volume.SetPath(*attrs.Get(path))
	if policy := attrs.Get(pullPolicy); policy != nil {
		p, err := openapi.NewImagePullPolicyFromValue(*policy)
		if err != nil {
			return nil, fmt.Errorf("pull-policy: %w", err)
		}
		volume.SetPullPolicy(*p)
	}
	if secret := attrs.Get(imagePullSecret); secret != nil {
		volume.SetImagePullSecret(*secret)
	}
	if n := attrs.Get(name); n != nil {
		volume.SetName(*n)
	}
	return volume, nil
}
