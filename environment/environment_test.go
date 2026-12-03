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

package environment

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/konveyor/move2kube/common"
	environmenttypes "github.com/konveyor/move2kube/types/environment"
	transformertypes "github.com/konveyor/move2kube/types/transformer"
	"github.com/sirupsen/logrus"
	logrustest "github.com/sirupsen/logrus/hooks/test"
)

func newTestLocalEnvironment(t *testing.T) (env *Environment, sourceDir string) {
	t.Helper()
	origTempPath := common.TempPath
	t.Cleanup(func() { common.TempPath = origTempPath })
	common.TempPath = t.TempDir()

	sourceDir = t.TempDir()
	envInfo := EnvInfo{
		Name:        "test",
		ProjectName: "test",
		Source:      sourceDir,
		Output:      t.TempDir(),
		Context:     t.TempDir(),
		EnvPlatformConfig: environmenttypes.EnvPlatformConfig{
			Platforms: []string{runtime.GOOS},
		},
	}
	env, err := NewEnvironment(envInfo, nil)
	if err != nil {
		t.Fatalf("failed to create the environment: %v", err)
	}
	t.Cleanup(func() { env.Destroy() })
	return env, sourceDir
}

func TestDownloadAndDecodeSourcePathMappings(t *testing.T) {
	// returns the messages that were logged at the error level
	captureErrors := func(t *testing.T) func() []string {
		t.Helper()
		hook := logrustest.NewGlobal()
		t.Cleanup(hook.Reset)
		return func() []string {
			msgs := []string{}
			for _, entry := range hook.AllEntries() {
				if entry.Level <= logrus.ErrorLevel {
					msgs = append(msgs, entry.Message)
				}
			}
			return msgs
		}
	}

	t.Run("source path mapping inside the source directory is kept as is", func(t *testing.T) {
		getErrors := captureErrors(t)
		env, sourceDir := newTestLocalEnvironment(t)
		appDir := filepath.Join(sourceDir, "samples", "docker-compose")
		if err := os.MkdirAll(appDir, 0o755); err != nil {
			t.Fatalf("failed to create the app directory: %v", err)
		}
		pms := []transformertypes.PathMapping{
			{Type: transformertypes.SourcePathMappingType, SrcPath: appDir, DestPath: "source"},
			{Type: transformertypes.SourcePathMappingType, SrcPath: appDir, DestPath: "source"},
		}
		got := *env.DownloadAndDecode(&pms, true).(*[]transformertypes.PathMapping)
		if len(got) != len(pms) {
			t.Fatalf("expected %d path mappings, got %d: %+v", len(pms), len(got), got)
		}
		if got[0].SrcPath != appDir || got[1].SrcPath != appDir {
			t.Fatalf("expected the source path %q to be unchanged, got %+v", appDir, got)
		}
		if errs := getErrors(); len(errs) != 0 {
			t.Fatalf("expected no errors to be logged, got %q", errs)
		}
	})

	t.Run("source path is mapped back to the source directory when not downloading the source", func(t *testing.T) {
		getErrors := captureErrors(t)
		env, sourceDir := newTestLocalEnvironment(t)
		appDir := filepath.Join(sourceDir, "app")
		if err := os.MkdirAll(appDir, 0o755); err != nil {
			t.Fatalf("failed to create the app directory: %v", err)
		}
		paths := []string{appDir}
		got := *env.DownloadAndDecode(&paths, false).(*[]string)
		if len(got) != 1 || got[0] != appDir {
			t.Fatalf("expected [%s], got %+v", appDir, got)
		}
		if errs := getErrors(); len(errs) != 0 {
			t.Fatalf("expected no errors to be logged, got %q", errs)
		}
	})

	t.Run("existing paths outside of the known directories are still reported", func(t *testing.T) {
		getErrors := captureErrors(t)
		env, _ := newTestLocalEnvironment(t)
		strayDir := t.TempDir()
		pms := []transformertypes.PathMapping{{Type: transformertypes.SourcePathMappingType, SrcPath: strayDir, DestPath: "source"}}
		env.DownloadAndDecode(&pms, true)
		errs := getErrors()
		if len(errs) == 0 || !strings.Contains(errs[0], "points to a unknown path") {
			t.Fatalf("expected an unknown path error to be logged, got %q", errs)
		}
	})

	t.Run("peer container source with the same path as the host source is still downloaded", func(t *testing.T) {
		sourceDir := t.TempDir()
		appDir := filepath.Join(sourceDir, "app")
		if err := os.MkdirAll(appDir, 0o755); err != nil {
			t.Fatalf("failed to create the app directory: %v", err)
		}
		fake := &fakeEnvInstance{source: sourceDir, context: sourceDir}
		env := &Environment{EnvInfo: EnvInfo{Source: sourceDir}, Env: fake, active: true}
		pms := []transformertypes.PathMapping{{Type: transformertypes.SourcePathMappingType, SrcPath: appDir, DestPath: "source"}}
		env.DownloadAndDecode(&pms, true)
		if len(fake.downloaded) != 1 || fake.downloaded[0] != appDir {
			t.Fatalf("expected %q to be downloaded from the environment, got %q", appDir, fake.downloaded)
		}
	})
}

// fakeEnvInstance is a non local environment whose source path equals the host source path.
type fakeEnvInstance struct {
	source, context string
	downloaded      []string
}

func (f *fakeEnvInstance) Reset() error                          { return nil }
func (f *fakeEnvInstance) Stat(name string) (fs.FileInfo, error) { return os.Stat(name) }
func (f *fakeEnvInstance) Download(envpath string) (string, error) {
	f.downloaded = append(f.downloaded, envpath)
	return envpath, nil
}
func (f *fakeEnvInstance) Upload(outpath string) (string, error) { return outpath, nil }
func (f *fakeEnvInstance) Exec(cmd environmenttypes.Command, envList []string) (string, string, int, error) {
	return "", "", 0, nil
}
func (f *fakeEnvInstance) Destroy() error     { return nil }
func (f *fakeEnvInstance) GetSource() string  { return f.source }
func (f *fakeEnvInstance) GetContext() string { return f.context }
