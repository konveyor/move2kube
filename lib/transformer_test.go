/*
 *  Copyright IBM Corporation 2023
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *        http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

package lib

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/konveyor/move2kube/common"
)

func TestGetSourceFSPath(t *testing.T) {
	origRemoteTempPath := common.RemoteTempPath
	t.Cleanup(func() { common.RemoteTempPath = origRemoteTempPath })
	common.RemoteTempPath = t.TempDir()

	// a repo that was already cloned during planning, no network access is needed to find it
	clonedRepo := filepath.Join(common.RemoteTempPath, common.RemoteSourcesFolder, "konveyor", "move2kube.git")
	if err := os.MkdirAll(filepath.Join(clonedRepo, "samples"), 0o755); err != nil {
		t.Fatalf("failed to create the fake cloned repo: %v", err)
	}

	t.Run("local path is returned unchanged", func(t *testing.T) {
		localDir := t.TempDir()
		got, err := getSourceFSPath(localDir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != localDir {
			t.Fatalf("expected %q, got %q", localDir, got)
		}
	})

	t.Run("empty path is returned unchanged", func(t *testing.T) {
		got, err := getSourceFSPath("")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "" {
			t.Fatalf("expected an empty path, got %q", got)
		}
	})

	t.Run("remote repo resolves to the existing clone", func(t *testing.T) {
		got, err := getSourceFSPath("git+https://github.com/konveyor/move2kube.git")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != clonedRepo {
			t.Fatalf("expected %q, got %q", clonedRepo, got)
		}
	})

	t.Run("remote repo with a path inside the repo", func(t *testing.T) {
		got, err := getSourceFSPath("git+https://github.com/konveyor/move2kube.git:/samples")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := filepath.Join(clonedRepo, "samples")
		if got != want {
			t.Fatalf("expected %q, got %q", want, got)
		}
	})
}
