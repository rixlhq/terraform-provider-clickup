package provider_test

import (
	"sort"
	"strings"
	"testing"
)

func TestClickUpOpenAPIV2Coverage(t *testing.T) {
	t.Parallel()
	spec := loadParitySpec(t, "../../ClickUp_PUBLIC_API_V2.json")
	checkOpenAPICoverage(t, "V2", spec, clickupV2DataSourceOps, clickupV2ResourceOps, excludedV2Operations)
}

func TestClickUpOpenAPIV3Coverage(t *testing.T) {
	t.Parallel()
	spec := loadParitySpec(t, "../../ClickUp_PUBLIC_API_V3.yaml")
	checkOpenAPICoverage(t, "V3", spec, clickupV3DataSourceOps, clickupV3ResourceOps, excludedV3Operations)
}

func TestClickUpRegistrationSymmetry(t *testing.T) {
	t.Parallel()

	registeredDS := collectRegisteredDataSources(t)
	for name := range registeredDS {
		_, inV2 := clickupV2DataSourceOps[name]
		_, inV3 := clickupV3DataSourceOps[name]
		if !inV2 && !inV3 {
			t.Errorf("registered data source %s missing from V2/V3 coverage maps", name)
		}
		if inV2 && inV3 {
			t.Errorf("registered data source %s appears in both V2 and V3 coverage maps", name)
		}
	}
	for name := range clickupV2DataSourceOps {
		if _, ok := registeredDS[name]; !ok {
			t.Errorf("clickupV2DataSourceOps references unregistered data source %s", name)
		}
	}
	for name := range clickupV3DataSourceOps {
		if _, ok := registeredDS[name]; !ok {
			t.Errorf("clickupV3DataSourceOps references unregistered data source %s", name)
		}
	}

	registeredRes := collectRegisteredResources(t)
	for name := range registeredRes {
		_, inV2 := clickupV2ResourceOps[name]
		_, inV3 := clickupV3ResourceOps[name]
		if !inV2 && !inV3 {
			t.Errorf("registered resource %s missing from V2/V3 coverage maps", name)
		}
		if inV2 && inV3 {
			t.Errorf("registered resource %s appears in both V2 and V3 coverage maps", name)
		}
	}
	for name := range clickupV2ResourceOps {
		if _, ok := registeredRes[name]; !ok {
			t.Errorf("clickupV2ResourceOps references unregistered resource %s", name)
		}
	}
	for name := range clickupV3ResourceOps {
		if _, ok := registeredRes[name]; !ok {
			t.Errorf("clickupV3ResourceOps references unregistered resource %s", name)
		}
	}
}

func checkOpenAPICoverage(
	t *testing.T,
	label string,
	spec paritySpec,
	dsOps map[string]openAPIOp,
	resOps map[string][]openAPIOp,
	excluded map[openAPIOp]string,
) {
	t.Helper()
	allOps := collectAllSpecOps(spec)
	covered := make(map[openAPIOp][]string)
	for name, op := range dsOps {
		key := openAPIOp{method: strings.ToUpper(op.method), path: normalizeOpenAPIPath(op.path)}
		covered[key] = append(covered[key], "data."+name)
	}
	for name, ops := range resOps {
		for _, op := range ops {
			key := openAPIOp{method: strings.ToUpper(op.method), path: normalizeOpenAPIPath(op.path)}
			covered[key] = append(covered[key], "resource."+name)
		}
	}

	normExcluded := make(map[openAPIOp]string, len(excluded))
	for op, reason := range excluded {
		key := openAPIOp{method: strings.ToUpper(op.method), path: normalizeOpenAPIPath(op.path)}
		normExcluded[key] = reason
		if _, exists := allOps[key]; !exists {
			t.Errorf("%s excluded operation %s %s no longer exists in spec", label, op.method, op.path)
		}
	}

	for op, owners := range covered {
		if _, exists := allOps[op]; !exists {
			t.Errorf("%s mapped operation %s %s (%s) does not exist in spec", label, op.method, op.path, strings.Join(owners, ", "))
		}
		if reason, isExcl := normExcluded[op]; isExcl {
			t.Errorf("%s operation %s %s is both mapped (%s) and excluded (%s)", label, op.method, op.path, strings.Join(owners, ", "), reason)
		}
	}

	assertNoUncoveredClickUpOps(t, label, allOps, covered, normExcluded)
}

func assertNoUncoveredClickUpOps(
	t *testing.T,
	label string,
	allOps map[openAPIOp]string,
	covered map[openAPIOp][]string,
	excluded map[openAPIOp]string,
) {
	t.Helper()
	var missing []openAPIOp
	for normOp := range allOps {
		if _, ok := covered[normOp]; ok {
			continue
		}
		if _, ok := excluded[normOp]; ok {
			continue
		}
		missing = append(missing, normOp)
	}
	sort.Slice(missing, func(i, j int) bool {
		if missing[i].path != missing[j].path {
			return missing[i].path < missing[j].path
		}
		return missing[i].method < missing[j].method
	})
	for _, op := range missing {
		t.Errorf("uncovered %s OpenAPI operation: %s %s", label, op.method, allOps[op])
	}
}
