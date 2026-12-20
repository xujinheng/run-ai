/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package oci

import (
	"github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/controlplane/api/specset/parser"
	openapi "github.com/dsx-ai-factory/run-ai/control-plane/workloads/pkg/client/generated"
)

func NewList(values []string) ([]openapi.OciInstance, error) {
	var objList = make([]openapi.OciInstance, 0)
	for _, value := range values {
		obj, err := NewOci(value)
		if err != nil {
			return nil, err
		}
		objList = append(objList, *obj)
	}
	return objList, nil
}

func NewOci(value string) (*openapi.OciInstance, error) {
	s := NewParser(value)
	err := s.Parse()
	if err != nil {
		return nil, err
	}

	oci, err := createOci(s)
	if err != nil {
		return nil, err
	}

	if policy := s.Get(PullPolicy); policy != nil {
		p, err := openapi.NewImagePullPolicyFromValue(*policy)
		if err != nil {
			return nil, err
		}
		oci.SetPullPolicy(*p)
	}
	if secret := s.Get(ImagePullSecret); secret != nil {
		oci.SetImagePullSecret(*secret)
	}
	return oci, nil
}

func createOci(s *parser.AttributeMapper) (*openapi.OciInstance, error) {
	var (
		err       error
		name      *string
		reference *string
		path      *string
	)
	err = parser.CheckMandatoryFields(s, Reference, Path)
	if err != nil {
		return nil, err
	}

	name = s.Get(Name)
	reference = s.Get(Reference)
	path = s.Get(Path)
	return &openapi.OciInstance{
		Name:      *openapi.NewNullableString(name),
		Reference: *openapi.NewNullableString(reference),
		Path:      *openapi.NewNullableString(path),
	}, nil
}
