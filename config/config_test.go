// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package config

import (
	"path/filepath"
	"strings"
	"testing"

	ini "gopkg.in/ini.v1"
)

func testCore() *Core {
	return &Core{
		Prompt:       "cmk",
		AsyncBlock:   true,
		Timeout:      1800,
		Output:       JSON,
		VerifyCert:   true,
		ProfileName:  "localcloud",
		AutoComplete: true,
		PostRequest:  true,
	}
}

func TestDefaultProfileSignatureAlgorithmSHA256(t *testing.T) {
	profile := defaultProfile()
	if profile.SignatureAlgorithm != SignatureAlgorithmHmacSHA256 {
		t.Fatalf("default signature algorithm = %q, want %q", profile.SignatureAlgorithm, SignatureAlgorithmHmacSHA256)
	}
}

func TestNormalizeSignatureAlgorithmCanonicalizesInput(t *testing.T) {
	tests := map[string]string{
		"":             SignatureAlgorithmHmacSHA256,
		" AUTO ":       SignatureAlgorithmHmacSHA256,
		"hmacsha256":   SignatureAlgorithmHmacSHA256,
		" HMACSHA256 ": SignatureAlgorithmHmacSHA256,
	}

	for input, want := range tests {
		got, err := NormalizeSignatureAlgorithm(input)
		if err != nil {
			t.Fatalf("NormalizeSignatureAlgorithm(%q) returned error: %v", input, err)
		}
		if got != want {
			t.Fatalf("NormalizeSignatureAlgorithm(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestSaveConfigMigratesSignatureAlgorithmToSHA256(t *testing.T) {
	for _, old := range []string{"", "auto", "HmacSHA1", "HmacSHA512", "HmacSHA256"} {
		t.Run(old, func(t *testing.T) {
			dir := t.TempDir()
			configFile := filepath.Join(dir, "config")
			conf := ini.Empty()
			conf.Section(ini.DEFAULT_SECTION).ReflectFrom(testCore())
			conf.Section("localcloud").ReflectFrom(&ServerProfile{
				URL:       DefaultACSAPIEndpoint,
				Username:  "admin",
				Password:  "password",
				Domain:    "/",
				APIKey:    "api-key",
				SecretKey: "secret-key",
			})
			for _, name := range []string{"localcloud", "inactive"} {
				if old == "" {
					conf.Section(name).DeleteKey("signaturealgorithm")
				} else {
					conf.Section(name).Key("signaturealgorithm").SetValue(old)
				}
			}
			if err := conf.SaveTo(configFile); err != nil {
				t.Fatal(err)
			}

			cfg := &Config{
				Dir:         dir,
				ConfigFile:  configFile,
				HistoryFile: filepath.Join(dir, "history"),
				Core:        testCore(),
			}
			saveConfig(cfg)

			updated := readConfig(cfg)
			for _, name := range []string{"localcloud", "inactive"} {
				if got := updated.Section(name).Key("signaturealgorithm").String(); got != SignatureAlgorithmHmacSHA256 {
					t.Fatalf("%s persisted signaturealgorithm = %q, want %q", name, got, SignatureAlgorithmHmacSHA256)
				}
			}
			if cfg.ActiveProfile.SignatureAlgorithm != SignatureAlgorithmHmacSHA256 {
				t.Fatalf("active profile signature algorithm = %q, want %q", cfg.ActiveProfile.SignatureAlgorithm, SignatureAlgorithmHmacSHA256)
			}
			if cfg.ActiveProfile.APIKey != "api-key" || cfg.ActiveProfile.SecretKey != "secret-key" {
				t.Fatal("migration changed credentials")
			}
		})
	}
}

func TestLegacySignatureAlgorithmsCannotBeSelected(t *testing.T) {
	for _, algorithm := range []string{"HmacSHA1", "HmacSHA512", "invalid"} {
		if _, err := NormalizeSignatureAlgorithm(algorithm); err == nil {
			t.Errorf("expected %s to be rejected", algorithm)
		}
	}
}

func TestPromptDoesNotClaimFIPSCompliance(t *testing.T) {
	cfg := &Config{
		Core: testCore(),
		ActiveProfile: &ServerProfile{
			SignatureAlgorithm: SignatureAlgorithmHmacSHA256,
		},
	}

	if got := cfg.GetPrompt(); strings.Contains(got, "fips") || !strings.Contains(got, "(localcloud)") {
		t.Fatalf("unexpected profile prompt = %q", got)
	}
}
