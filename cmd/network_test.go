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

package cmd

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/apache/cloudstack-cloudmonkey/config"
)

const testAPIKey = "Mold+Key ~*한글"
const testSecretKey = "fixture-secret-do-not-use"

func newTestRequest(t *testing.T, serverURL, algorithm string) *Request {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.Config{
		Dir: dir, ConfigFile: filepath.Join(dir, "config"), HistoryFile: filepath.Join(dir, "history"),
		Core: &config.Core{Prompt: "cmk", Timeout: 30, Output: config.JSON, VerifyCert: true, ProfileName: "europa", PostRequest: true},
		ActiveProfile: &config.ServerProfile{
			URL: serverURL, Domain: "/", APIKey: testAPIKey, SecretKey: testSecretKey,
			SignatureAlgorithm: algorithm, Client: &http.Client{Timeout: 5 * time.Second},
		},
	}
	t.Cleanup(func() {
		if cfg.Cancel != nil {
			cfg.Cancel()
		}
	})
	return NewRequest(GetAPIHandler(), cfg, nil, false)
}

func TestMoldSigningVector(t *testing.T) {
	data, err := os.ReadFile("testdata/mold-signing.json")
	if err != nil {
		t.Fatal(err)
	}
	var vector struct {
		Secret, Canonical, Signature string
		Params                       map[string]string
	}
	if err := json.Unmarshal(data, &vector); err != nil {
		t.Fatal(err)
	}
	params := make(url.Values)
	for key, value := range vector.Params {
		params.Set(key, value)
	}
	canonical := strings.ToLower(encodeRequestParams(params))
	if canonical != vector.Canonical {
		t.Fatalf("canonical request = %q, want %q", canonical, vector.Canonical)
	}
	signature, err := signRequest(canonical, vector.Secret, config.SignatureAlgorithmHmacSHA256)
	if err != nil {
		t.Fatal(err)
	}
	if signature != vector.Signature {
		t.Fatalf("signature = %q, want %q", signature, vector.Signature)
	}
}

// Independently model the server's Java URLEncoder contract, without the client encoder.
func moldSignature(params url.Values) string {
	keys := make([]string, 0, len(params))
	for key := range params {
		if key != "signature" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	var pairs []string
	for _, key := range keys {
		var encoded strings.Builder
		for _, b := range []byte(params.Get(key)) {
			switch {
			case b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b >= '0' && b <= '9', strings.ContainsRune("-_.*", rune(b)):
				encoded.WriteByte(b)
			default:
				fmt.Fprintf(&encoded, "%%%02X", b)
			}
		}
		pairs = append(pairs, key+"="+encoded.String())
	}
	mac := hmac.New(sha256.New, []byte(testSecretKey))
	mac.Write([]byte(strings.ToLower(strings.Join(pairs, "&"))))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func TestMoldKeyAuthentication(t *testing.T) {
	for _, post := range []bool{false, true} {
		for _, algorithm := range []string{"", "auto", config.SignatureAlgorithmHmacSHA256} {
			t.Run(fmt.Sprintf("post=%t/algorithm=%s", post, algorithm), func(t *testing.T) {
				var calls int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					atomic.AddInt32(&calls, 1)
					if err := req.ParseForm(); err != nil {
						t.Error(err)
						w.WriteHeader(400)
						return
					}
					method := http.MethodGet
					if post {
						method = http.MethodPost
					}
					if req.Method != method {
						t.Errorf("HTTP method = %s, want %s", req.Method, method)
					}
					p := req.Form
					if p.Get("command") != "listZones" || p.Get("apiKey") != testAPIKey || p.Get("name") != "a b+c%*~한글" || p.Get("signatureversion") != "3" || p.Get("response") != "json" {
						t.Error("request parameters did not survive transport")
					}
					if p.Has("username") || p.Has("password") || p.Has("secretkey") || p.Has("sessionkey") {
						t.Error("key authentication sent session credentials")
					}
					expires, err := time.Parse(time.RFC3339, p.Get("expires"))
					if err != nil || !expires.After(time.Now()) || expires.After(time.Now().Add(16*time.Minute)) {
						t.Error("invalid signed expiration")
					}
					if p.Get("signature") != moldSignature(p) {
						t.Error("Mold rejected HMAC-SHA256 signature")
						w.WriteHeader(401)
						return
					}
					fmt.Fprint(w, `{"listzonesresponse":{"count":0,"zone":[]}}`)
				}))
				defer server.Close()
				request := newTestRequest(t, server.URL, algorithm)
				request.Config.Core.PostRequest = post
				request.Config.ActiveProfile.Username = "admin"
				request.Config.ActiveProfile.Password = "unused-password"
				if _, err := NewAPIRequest(request, "listZones", []string{"name=a b+c%*~한글"}, false); err != nil {
					t.Fatal(err)
				}
				if got := atomic.LoadInt32(&calls); got != 1 {
					t.Fatalf("request count = %d, want one command with no algorithm probe", got)
				}
			})
		}
	}
}

func TestKeyAuthenticationDoesNotRetryOrFallBackToLogin(t *testing.T) {
	for _, status := range []int{401, 403, 500} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			var calls int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				atomic.AddInt32(&calls, 1)
				req.ParseForm()
				if req.Form.Get("command") != "deployVirtualMachine" || req.Form.Get("signature") != moldSignature(req.Form) {
					t.Error("expected the original command signed with SHA256")
				}
				w.WriteHeader(status)
				fmt.Fprintf(w, `{"errorresponse":{"errorcode":%d,"errortext":"request rejected"}}`, status)
			}))
			defer server.Close()
			request := newTestRequest(t, server.URL, "auto")
			request.Config.ActiveProfile.Username, request.Config.ActiveProfile.Password = "admin", "unused-password"
			if _, err := NewAPIRequest(request, "deployVirtualMachine", nil, false); err == nil {
				t.Fatal("expected API error")
			}
			if got := atomic.LoadInt32(&calls); got != 1 {
				t.Fatalf("request count = %d, want 1 without fallback or replay", got)
			}
		})
	}
}

func TestPasswordAuthenticationStillUsesSession(t *testing.T) {
	for _, post := range []bool{false, true} {
		t.Run(fmt.Sprintf("post=%t", post), func(t *testing.T) {
			var calls int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				atomic.AddInt32(&calls, 1)
				req.ParseForm()
				if req.Form.Get("command") == "login" {
					if req.Method != http.MethodPost || req.Form.Get("username") != "admin" || req.Form.Get("password") != "test-password" {
						t.Error("login credentials or method changed")
					}
					http.SetCookie(w, &http.Cookie{Name: "sessionkey", Value: "test-session", Path: "/"})
					fmt.Fprint(w, `{"loginresponse":{"sessionkey":"test-session"}}`)
					return
				}
				if req.Form.Get("command") != "listZones" || req.Form.Get("sessionkey") != "test-session" || req.Form.Has("signature") || req.Form.Has("apiKey") {
					t.Error("expected unsigned session authentication")
				}
				fmt.Fprint(w, `{"listzonesresponse":{"count":0,"zone":[]}}`)
			}))
			defer server.Close()
			request := newTestRequest(t, server.URL, config.SignatureAlgorithmHmacSHA256)
			request.Config.Core.PostRequest = post
			profile := request.Config.ActiveProfile
			profile.APIKey, profile.SecretKey = "", ""
			profile.Username, profile.Password = "admin", "test-password"
			profile.Client.Jar, _ = cookiejar.New(nil)
			if _, err := NewAPIRequest(request, "listZones", nil, false); err != nil {
				t.Fatal(err)
			}
			if got := atomic.LoadInt32(&calls); got != 2 {
				t.Fatalf("request count = %d, want login and listZones", got)
			}
		})
	}
}
