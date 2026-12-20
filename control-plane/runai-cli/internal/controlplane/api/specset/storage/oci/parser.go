/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package oci

import (
	mapset "github.com/deckarep/golang-set/v2"
	"github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/controlplane/api/specset/parser"
)

const (
	Name            = "name"
	Reference       = "reference"
	Path            = "path"
	PullPolicy      = "pull-policy"
	ImagePullSecret = "image-pull-secret"

	ParserName = "OCIParser"
)

var (
	OCI = []string{Name, Reference, Path, PullPolicy, ImagePullSecret}
)

// name=NAME,reference=REF,path=PATH,pull-policy=Always|IfNotPresent|Never,image-pull-secret=SECRET

func NewParser(value string) *parser.AttributeMapper {
	return parser.NewAttributeMapper(value, parser.NewLooseMapParser(ParserName, mapset.NewSet[string](OCI...)))
}
