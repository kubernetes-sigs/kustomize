// Copyright 2019 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package set

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
	"sigs.k8s.io/kustomize/api/konfig"
	"sigs.k8s.io/kustomize/api/types"
	"sigs.k8s.io/kustomize/kustomize/v5/commands/internal/kustfile"
	"sigs.k8s.io/kustomize/kustomize/v5/commands/internal/util"
	"sigs.k8s.io/kustomize/kyaml/filesys"
)

type setLabelOptions struct {
	metadata              map[string]string
	mapValidator          func(map[string]string) error
	labelsWithoutSelector bool
	includeTemplates      bool
}

// newCmdSetLabel sets one or more labels in the kustomization file.
func newCmdSetLabel(fSys filesys.FileSystem, v func(map[string]string) error) *cobra.Command {
	var o setLabelOptions
	o.mapValidator = v
	cmd := &cobra.Command{
		Use: "label",
		Short: "Sets one or more labels in " +
			konfig.DefaultKustomizationFileName(),
		Example: `
		set label {labelKey1:labelValue1} {labelKey2:labelValue2}`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.runE(args, fSys, o.setLabels)
		},
	}
	cmd.Flags().BoolVar(&o.labelsWithoutSelector, "without-selector", false,
		"set labels without selector",
	)
	cmd.Flags().BoolVar(&o.includeTemplates, "include-templates", false,
		"include labels in templates (requires --without-selector)",
	)
	return cmd
}

func (o *setLabelOptions) runE(
	args []string, fSys filesys.FileSystem, setter func(*types.Kustomization) error) error {
	err := o.validateAndParse(args)
	if err != nil {
		return err
	}
	kf, err := kustfile.NewKustomizationFile(fSys)
	if err != nil {
		return err
	}
	m, err := kf.Read()
	if err != nil {
		return err
	}
	err = setter(m)
	if err != nil {
		return err
	}
	return kf.Write(m)
}

// validateAndParse validates `set` commands and parses them into o.metadata
func (o *setLabelOptions) validateAndParse(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("must specify label")
	}
	if !o.labelsWithoutSelector && o.includeTemplates {
		return fmt.Errorf("--without-selector flag must be specified for --include-templates to work")
	}
	m, err := util.ConvertSliceToMap(args, "label")
	if err != nil {
		return err
	}
	if err = o.mapValidator(m); err != nil {
		return err
	}
	o.metadata = m
	return nil
}

func (o *setLabelOptions) setLabels(m *types.Kustomization) error {
	if o.labelsWithoutSelector {
		return o.writeToLabels(m)
	}
	if err := o.removeKeysFromLabels(m); err != nil {
		return err
	}
	if m.CommonLabels == nil {
		m.CommonLabels = make(map[string]string)
	}
	return o.writeToMap(m.CommonLabels)
}

func (o *setLabelOptions) removeKeysFromLabels(m *types.Kustomization) error {
	if len(m.Labels) == 0 {
		return nil
	}
	keys := make([]string, 0, len(o.metadata))
	for k := range o.metadata {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, ml := range m.Labels {
		if len(ml.FieldSpecs) == 0 && !ml.IncludeTemplates && !ml.IncludeVolumeClaimTemplates {
			continue
		}
		for _, k := range keys {
			if _, ok := ml.Pairs[k]; ok {
				return fmt.Errorf("cannot move label %q from labels entry with custom fields, includeTemplates, or includeVolumeClaimTemplates to commonLabels", k)
			}
		}
	}
	filtered := m.Labels[:0]
	for _, ml := range m.Labels {
		removed := false
		for k := range o.metadata {
			if _, ok := ml.Pairs[k]; ok {
				delete(ml.Pairs, k)
				removed = true
			}
		}
		if removed && len(ml.Pairs) == 0 {
			continue
		}
		filtered = append(filtered, ml)
	}
	if len(filtered) == 0 {
		m.Labels = nil
		return nil
	}
	m.Labels = filtered
	return nil
}

func (o *setLabelOptions) writeToMap(m map[string]string) error {
	for k, v := range o.metadata {
		m[k] = v
	}
	return nil
}

func (o *setLabelOptions) writeToLabels(m *types.Kustomization) error {
	lbl := types.Label{
		Pairs:            make(map[string]string),
		IncludeSelectors: false,
		IncludeTemplates: o.includeTemplates,
	}
	for k, v := range o.metadata {
		if m.CommonLabels != nil {
			delete(m.CommonLabels, k)
		}
		if i, ok := o.findLabelKeyIndex(m, lbl, k); ok {
			m.Labels[i].Pairs[k] = v
			continue
		}
		if i, ok := o.findLabelIndex(m, lbl); ok {
			if m.Labels[i].Pairs == nil {
				m.Labels[i].Pairs = make(map[string]string)
			}
			m.Labels[i].Pairs[k] = v
			continue
		}
		lbl.Pairs[k] = v
		m.Labels = append(m.Labels, lbl)
	}
	if len(m.CommonLabels) == 0 {
		m.CommonLabels = nil
	}
	return nil
}

func (o *setLabelOptions) matchLabelSettings(existing, target types.Label) bool {
	return existing.IncludeSelectors == target.IncludeSelectors &&
		existing.IncludeTemplates == target.IncludeTemplates &&
		!existing.IncludeVolumeClaimTemplates &&
		len(existing.FieldSpecs) == 0
}

func (o *setLabelOptions) findLabelIndex(m *types.Kustomization, lbl types.Label) (int, bool) {
	for i, ml := range m.Labels {
		if o.matchLabelSettings(ml, lbl) {
			return i, true
		}
	}
	return 0, false
}

func (o *setLabelOptions) findLabelKeyIndex(m *types.Kustomization, lbl types.Label, key string) (int, bool) {
	for i, ml := range m.Labels {
		if o.matchLabelSettings(ml, lbl) {
			if _, ok := ml.Pairs[key]; ok {
				return i, true
			}
		}
	}
	return 0, false
}
