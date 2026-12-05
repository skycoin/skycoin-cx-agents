package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// clientMethodRoutes maps each method of api.Client to the Route
// variables it names, read from the source of agent-server-api-go.
func clientMethodRoutes(t *testing.T) map[string][]string {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join("..", "agent-server-api-go", "*.go"))
	routes := map[string][]string{}
	fileSet := token.NewFileSet()
	for _, file := range files {
		parsed, err := parser.ParseFile(fileSet, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, declaration := range parsed.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Recv == nil || function.Body == nil {
				continue
			}
			ast.Inspect(function.Body, func(node ast.Node) bool {
				if ident, ok := node.(*ast.Ident); ok && len(ident.Name) > 5 && ident.Name[:5] == "Route" && ident.Name != "RoutePath" {
					routes[function.Name.Name] = append(routes[function.Name.Name], ident.Name)
				}
				return true
			})
		}
	}
	return routes
}

// TestFunctionalGUIRoutesAreCLIRoutes is the T58i check that every API route the
// GUI calls is an operation of the CLI too.
func TestFunctionalGUIRoutesAreCLIRoutes(t *testing.T) {
	methods := clientMethodRoutes(t)
	cli := map[string]bool{}
	for _, c := range commands {
		cli[c.route.Pattern()] = true
		for _, more := range commandRoutesMore[c.commandName] {
			cli[more.Pattern()] = true
		}
	}
	patterns := routeVariables(t)
	files, _ := filepath.Glob(filepath.Join("..", "agent-server-webgui-main-go", "*.go"))
	if len(files) == 0 {
		t.Fatal("no GUI source")
	}
	called := map[string]bool{}
	fileSet := token.NewFileSet()
	for _, file := range files {
		parsed, err := parser.ParseFile(fileSet, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(parsed, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if receiver, ok := selector.X.(*ast.Ident); ok && (receiver.Name == "client" || receiver.Name == "followClient") {
				called[selector.Sel.Name] = true
			}
			return true
		})
	}
	if len(called) < 10 {
		t.Fatalf("the GUI calls only %d client methods: %v", len(called), called)
	}
	var missing []string
	for method := range called {
		routes, known := methods[method]
		if !known {
			t.Errorf("the GUI calls %s, which is not a client method naming a route", method)
			continue
		}
		for _, route := range routes {
			if !cli[patterns[route]] {
				missing = append(missing, method+" "+route)
			}
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Fatalf("GUI routes with no CLI command: %v", missing)
	}
}

// routeVariables maps each Route variable of agent-server-api-go to its
// pattern, "METHOD PATH".
func routeVariables(t *testing.T) map[string]string {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join("..", "agent-server-api-go", "*.go"))
	patterns := map[string]string{}
	fileSet := token.NewFileSet()
	for _, file := range files {
		parsed, err := parser.ParseFile(fileSet, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(parsed, func(node ast.Node) bool {
			spec, ok := node.(*ast.ValueSpec)
			if !ok || len(spec.Values) != len(spec.Names) {
				return true
			}
			for i, value := range spec.Values {
				literal, ok := value.(*ast.CompositeLit)
				if !ok || len(literal.Elts) != 2 {
					continue
				}
				method, ok1 := literal.Elts[0].(*ast.BasicLit)
				path, ok2 := literal.Elts[1].(*ast.BasicLit)
				if ok1 && ok2 {
					patterns[spec.Names[i].Name] = strings.Trim(method.Value, `"`) + " " + strings.Trim(path.Value, `"`)
				}
			}
			return true
		})
	}
	return patterns
}
