package console

import (
    "os"
    "strings"
    "testing"

    "github.com/chenyme/grok2api/backend/internal/domain/account"
)

func TestLocalDryRunFreshConsoleToken(t *testing.T) {
    data, err := os.ReadFile("/home/bobby/grok/console-import-canary/one-token.txt")
    if err != nil { t.Fatal(err) }
    seeds, err := parseImportedCredentials(data)
    if err != nil { t.Fatal(err) }
    if len(seeds) != 1 { t.Fatalf("seeds=%d", len(seeds)) }
    s := seeds[0]
    if s.Provider != account.ProviderConsole { t.Fatalf("provider=%s", s.Provider) }
    if s.AuthType != account.AuthTypeSSO { t.Fatalf("auth=%s", s.AuthType) }
    if !strings.HasPrefix(s.SourceKey, "console-sso:") { t.Fatal("bad source key") }
    if strings.TrimSpace(s.AccessToken) == "" { t.Fatal("empty token") }
    t.Log("dry-run parser accepted exactly one Console SSO credential")
}
