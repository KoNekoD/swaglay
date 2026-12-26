package rest

import (
	"flag"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"strconv"

	"golang.org/x/tools/go/packages"
)

// Keep only constant names and values. The package syntax and type information
// can be released as soon as the package has been indexed.
type enumIndex map[string][]constant.Value

func Get(ty reflect.Type) ([]any, error) {
	return enumCache(nil).values(ty)
}

type enumCache map[string]enumIndex

func (cache enumCache) values(ty reflect.Type) ([]any, error) {
	path := ty.PkgPath()
	index, ok := cache[path]
	if !ok {
		var err error
		index, err = loadEnums(ty)
		if err != nil {
			return nil, err
		}
		if cache != nil {
			cache[path] = index
		}
	}
	var values []any
	for _, v := range index[path+"."+ty.Name()] {
		switch v.Kind() {
		case constant.String:
			values = append(values, constant.StringVal(v))
		case constant.Int:
			n, err := strconv.Atoi(v.ExactString())
			if err != nil {
				return nil, fmt.Errorf("could not parse enum %s value: %q", ty.Name(), v.ExactString())
			}
			values = append(values, n)
		default:
			values = append(values, v.ExactString())
		}
	}
	return values, nil
}

func loadEnums(ty reflect.Type) (enumIndex, error) {
	index := enumIndex{}
	config := &packages.Config{
		Mode: packages.NeedName |
			packages.NeedFiles |
			packages.NeedCompiledGoFiles |
			packages.NeedTypes |
			packages.NeedSyntax |
			packages.NeedTypesInfo,
		// Only look in test files if a test is in progress.
		Tests: flag.Lookup("test.v") != nil,
	}
	config.Fset = token.NewFileSet()
	pkgs, err := packages.Load(config, ty.PkgPath())
	if err != nil {
		return nil, fmt.Errorf("could not load package %q", ty.PkgPath())
	}
	for _, p := range pkgs {
		for _, syn := range p.Syntax {
			for _, d := range syn.Decls {
				group, ok := d.(*ast.GenDecl)
				if !ok || group.Tok != token.CONST {
					continue
				}
				for _, sp := range group.Specs {
					for _, name := range sp.(*ast.ValueSpec).Names {
						c, ok := p.TypesInfo.Defs[name].(*types.Const)
						if !ok {
							continue
						}
						key := c.Type().String()
						index[key] = append(index[key], c.Val())
					}
				}
			}
		}
	}
	return index, nil
}
