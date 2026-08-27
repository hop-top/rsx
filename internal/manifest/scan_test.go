package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanAllEcosystems(t *testing.T) {
	dir := t.TempDir()

	tests := []struct {
		name      string
		file      string
		content   string
		subdir    string
		wantDeps  int
		ecosystem string
	}{
		{
			name:      "Go",
			file:      "go.mod",
			content:   "module example.com/test\nrequire github.com/spf13/cobra v1.10.2\n",
			wantDeps:  1,
			ecosystem: "go",
		},
		{
			name:      "NPM",
			file:      "package.json",
			content:   `{"dependencies":{"react":"18.3.0"}}`,
			wantDeps:  1,
			ecosystem: "npm",
		},
		{
			name:      "Cargo",
			file:      "Cargo.toml",
			content:   "[dependencies]\nserde = \"1.0\"\n",
			wantDeps:  1,
			ecosystem: "cargo",
		},
		{
			name:      "NuGet Root",
			file:      "project.assets.json",
			content:   `{"targets":{".NETCoreApp,Version=v3.1":{"Newtonsoft.Json/12.0.3":{"type":"package"}}}}`,
			wantDeps:  1,
			ecosystem: "nuget",
		},
		{
			name:      "NuGet Obj",
			file:      "project.assets.json",
			subdir:    "obj",
			content:   `{"targets":{".NETCoreApp,Version=v3.1":{"Microsoft.Extensions.Logging/5.0.0":{"type":"package"}}}}`,
			wantDeps:  1,
			ecosystem: "nuget",
		},
		{
			name:      "Ruby",
			file:      "Gemfile.lock",
			content:   "GEM\n  remote: https://rubygems.org/\n  specs:\n    rails (7.1.0)\n",
			wantDeps:  1,
			ecosystem: "rubygems",
		},
		{
			name:      "PHP",
			file:      "composer.lock",
			content:   `{"packages":[{"name":"laravel/framework","version":"v10.0.0"}],"packages-dev":[]}`,
			wantDeps:  1,
			ecosystem: "packagist",
		},
		{
			name:      "Python",
			file:      "requirements.txt",
			content:   "requests==2.31.0\n# comment\nflask>=3.0.0\n",
			wantDeps:  2,
			ecosystem: "pip",
		},
		{
			name:      "CocoaPods",
			file:      "Podfile.lock",
			content:   "PODS:\n  - AFNetworking (4.0.1)\n",
			wantDeps:  1,
			ecosystem: "cocoapods",
		},
		{
			name:      "SPM",
			file:      "Package.resolved",
			content:   `{"pins":[{"identity":"alamofire","location":"https://github.com/Alamofire/Alamofire","state":{"version":"5.8.1"}}],"version":2}`,
			wantDeps:  1,
			ecosystem: "swift",
		},
		{
			name:      "Android Groovy",
			file:      "build.gradle",
			content:   "dependencies {\n    implementation 'com.google.code.gson:gson:2.8.6'\n}",
			wantDeps:  1,
			ecosystem: "maven",
		},
		{
			name:      "Java Maven",
			file:      "pom.xml",
			content:   `<project><dependencies><dependency><groupId>org.junit.jupiter</groupId><artifactId>junit-jupiter</artifactId><version>5.10.0</version></dependency></dependencies></project>`,
			wantDeps:  1,
			ecosystem: "maven",
		},
		{
			name:      "Dart Flutter",
			file:      "pubspec.lock",
			content:   "packages:\n  http:\n    version: \"1.1.0\"\n",
			wantDeps:  1,
			ecosystem: "pub",
		},
		{
			name:      "Elixir",
			file:      "mix.lock",
			content:   `%{"phoenix": {:hex, :phoenix, "1.7.10", "hash", [:mix], [], "hexpm", "hash"}}`,
			wantDeps:  1,
			ecosystem: "hex",
		},
		{
			name:      "CPP vcpkg",
			file:      "vcpkg.json",
			content:   `{"dependencies":["fmt","zlib"]}`,
			wantDeps:  2,
			ecosystem: "vcpkg",
		},
		{
			name:      "Deno",
			file:      "deno.json",
			content:   `{"imports":{"std/":"https://deno.land/std@0.200.0/"}}`,
			wantDeps:  1,
			ecosystem: "deno",
		},
		{
			name:      "Zig",
			file:      "build.zig.zon",
			content:   ".{\n  .name = \"my-project\",\n  .dependencies = .{\n    .zap = .{\n      .url = \"...\"\n    }\n  }\n}",
			wantDeps:  1,
			ecosystem: "zig",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := dir
			if tt.subdir != "" {
				base = filepath.Join(dir, tt.subdir)
				if err := os.MkdirAll(base, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			path := filepath.Join(base, tt.file)
			if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(path)
			if tt.subdir != "" {
				defer os.RemoveAll(base)
			}

			_, deps, err := Scan(dir)
			if err != nil {
				t.Fatalf("Scan failed: %v", err)
			}

			found := false
			count := 0
			for _, d := range deps {
				if d.Ecosystem == tt.ecosystem {
					count++
					found = true
				}
			}

			if count != tt.wantDeps {
				t.Errorf("expected %d deps for %s, got %d", tt.wantDeps, tt.ecosystem, count)
			}
			if !found {
				t.Errorf("ecosystem %s not found in results", tt.ecosystem)
			}
		})
	}
}

func TestGuessRepoFromDependency(t *testing.T) {
	tests := []struct {
		dep  string
		want string
	}{
		{"github.com/spf13/cobra", "github.com/spf13/cobra"},
		{"github.com/spf13/cobra/v2", "github.com/spf13/cobra"},
		{"golang.org/x/mod", "golang.org/x/mod"},
		{"invalid", ""},
	}

	for _, tt := range tests {
		got := guessRepoFromDependency(tt.dep)
		if got != tt.want {
			t.Errorf("guessRepoFromDependency(%q) = %q, want %q", tt.dep, got, tt.want)
		}
	}
}
