/*
Copyright 2026 Chainguard, Inc.
SPDX-License-Identifier: Apache-2.0
*/

package maven

import (
	"testing"

	"github.com/chainguard-dev/gopom"
	"github.com/google/go-cmp/cmp"
)

// TestPatchProject_MissingDependenciesKeepRequestOrder checks that
// dependencies added to <dependencyManagement> appear in the order they were
// requested, so the same request always writes the same POM. The patch is run
// repeatedly because a wrong order may only show up on some runs.
func TestPatchProject_MissingDependenciesKeepRequestOrder(t *testing.T) {
	// Pins TomEE's root POM does not declare.
	patches := []Patch{
		{GroupID: "com.fasterxml.jackson.core", ArtifactID: "jackson-core", Version: "2.21.7"},
		{GroupID: "io.netty", ArtifactID: "netty-codec-http", Version: "4.1.128.Final"},
		{GroupID: "org.yaml", ArtifactID: "snakeyaml", Version: "2.4"},
		{GroupID: "commons-io", ArtifactID: "commons-io", Version: "2.20.0"},
		{GroupID: "org.apache.commons", ArtifactID: "commons-lang3", Version: "3.18.0"},
		{GroupID: "com.google.guava", ArtifactID: "guava", Version: "33.4.8-jre"},
	}
	want := make([]string, 0, len(patches))
	for _, p := range patches {
		want = append(want, p.GroupID+":"+p.ArtifactID)
	}

	for range 20 {
		project, err := PatchProject(t.Context(), &gopom.Project{}, patches, nil)
		if err != nil {
			t.Fatalf("PatchProject() error = %v", err)
		}
		managed := *project.DependencyManagement.Dependencies
		got := make([]string, 0, len(managed))
		for _, dep := range managed {
			got = append(got, dep.GroupID+":"+dep.ArtifactID)
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Fatalf("dependencyManagement order (-want, +got):\n%s", diff)
		}
	}
}
