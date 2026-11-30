package migrations_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestProductRidingUseCatalogKeysMatchAdminAndHubDatabaseContract(t *testing.T) {
	domainKeys := readProductRidingUseDomainCatalogKeys(t, "../internal/domain/product/product_riding_use_catalog.go")
	adminKeys := readProductRidingUseAdminChoiceKeys(t, "../web/admin/src/modules/product/productRidingUseFormChoices.ts")
	if !sameProductRidingUseKeySet(domainKeys, adminKeys) {
		t.Fatalf("Admin product riding-use choices differ from the Go catalog: Go=%v Admin=%v", sortedProductRidingUseKeys(domainKeys), sortedProductRidingUseKeys(adminKeys))
	}

	hubMigration := readLatestProductRidingUseHubDatabaseConstraintMigration(t)
	databaseKeys := readProductRidingUseHubDatabaseConstraintKeys(t, hubMigration)
	if !sameProductRidingUseKeySet(domainKeys, databaseKeys) {
		t.Fatalf("hub database riding-use constraint differs from the Go catalog: Go=%v Database=%v", sortedProductRidingUseKeys(domainKeys), sortedProductRidingUseKeys(databaseKeys))
	}
}

func readLatestProductRidingUseHubDatabaseConstraintMigration(t *testing.T) string {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read migration directory: %v", err)
	}
	definitionPattern := regexp.MustCompile(`(?i)CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION\s+is_valid_hub_product_riding_uses\s*\(`)
	latestVersion := -1
	latestSQL := ""
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") {
			continue
		}
		versionText, _, ok := strings.Cut(entry.Name(), "_")
		if !ok {
			continue
		}
		version, err := strconv.Atoi(versionText)
		if err != nil {
			continue
		}
		contents, err := os.ReadFile(entry.Name())
		if err != nil {
			t.Fatalf("read migration %s: %v", entry.Name(), err)
		}
		if version > latestVersion && definitionPattern.Match(contents) {
			latestVersion = version
			latestSQL = string(contents)
		}
	}
	if latestVersion < 0 {
		t.Fatal("no migration definition for the hub product riding-use database contract was found")
	}
	t.Logf("checking riding-use database contract from migration %d", latestVersion)
	return latestSQL
}

func readProductRidingUseDomainCatalogKeys(t *testing.T, path string) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatalf("parse Go riding-use catalog: %v", err)
	}
	for _, declaration := range file.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if !ok || general.Tok != token.VAR {
			continue
		}
		for _, rawSpecification := range general.Specs {
			value, ok := rawSpecification.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for index, name := range value.Names {
				if name.Name != "productRidingUseCatalog" {
					continue
				}
				if index >= len(value.Values) {
					t.Fatal("Go product riding-use catalog has no initializer")
				}
				literal, ok := value.Values[index].(*ast.CompositeLit)
				if !ok {
					t.Fatal("Go product riding-use catalog is not a map literal")
				}
				keys := make([]string, 0, len(literal.Elts))
				for _, element := range literal.Elts {
					entry, ok := element.(*ast.KeyValueExpr)
					if !ok {
						t.Fatal("Go product riding-use catalog contains a non-keyed entry")
					}
					key, ok := entry.Key.(*ast.BasicLit)
					if !ok || key.Kind != token.STRING {
						t.Fatal("Go product riding-use catalog contains a non-string key")
					}
					unquoted, err := strconv.Unquote(key.Value)
					if err != nil {
						t.Fatalf("unquote Go product riding-use key: %v", err)
					}
					keys = append(keys, unquoted)
				}
				return keys
			}
		}
	}
	t.Fatal("Go product riding-use catalog was not found")
	return nil
}

func readProductRidingUseAdminChoiceKeys(t *testing.T, path string) []string {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read Admin product riding-use choices: %v", err)
	}
	choicePattern := regexp.MustCompile(`\{\s*value:\s*'([^']+)'`)
	matches := choicePattern.FindAllSubmatch(contents, -1)
	keys := make([]string, 0, len(matches))
	for _, match := range matches {
		keys = append(keys, string(match[1]))
	}
	if len(keys) == 0 {
		t.Fatal("Admin product riding-use choices were not found")
	}
	return keys
}

func readProductRidingUseHubDatabaseConstraintKeys(t *testing.T, migration string) []string {
	t.Helper()
	definitionPattern := regexp.MustCompile(`(?i)CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION\s+is_valid_hub_product_riding_uses\s*\(`)
	definition := definitionPattern.FindStringIndex(migration)
	if len(definition) != 2 {
		t.Fatal("latest hub product riding-use migration has no validator function")
	}
	functionBodyStart := strings.Index(migration[definition[1]:], "AS $$")
	if functionBodyStart < 0 {
		t.Fatal("latest hub product riding-use validator has no SQL body")
	}
	functionBodyStart += definition[1] + len("AS $$")
	functionBodyEnd := strings.Index(migration[functionBodyStart:], "$$;")
	if functionBodyEnd < 0 {
		t.Fatal("latest hub product riding-use validator has no closing dollar quote")
	}
	functionBody := migration[functionBodyStart : functionBodyStart+functionBodyEnd]
	constraintPattern := regexp.MustCompile(`(?is)WHERE\s+value\s+NOT\s+IN\s*\((.*?)\)`)
	constraint := constraintPattern.FindStringSubmatch(functionBody)
	if len(constraint) != 2 {
		t.Fatal("latest hub product riding-use migration has no value constraint")
	}
	keyPattern := regexp.MustCompile(`'([^']+)'`)
	matches := keyPattern.FindAllStringSubmatch(constraint[1], -1)
	keys := make([]string, 0, len(matches))
	for _, match := range matches {
		keys = append(keys, match[1])
	}
	if len(keys) == 0 {
		t.Fatal("latest hub product riding-use database constraint has no keys")
	}
	return keys
}

func sameProductRidingUseKeySet(left, right []string) bool {
	leftKeys, rightKeys := sortedProductRidingUseKeys(left), sortedProductRidingUseKeys(right)
	if len(leftKeys) != len(rightKeys) {
		return false
	}
	for index := range leftKeys {
		if leftKeys[index] != rightKeys[index] {
			return false
		}
	}
	return true
}

func sortedProductRidingUseKeys(keys []string) []string {
	sorted := append([]string(nil), keys...)
	sort.Strings(sorted)
	return sorted
}
