package generate

import (
	"log"
	"os"
	"sort"
	"time"

	"github.com/fatih/color"
	"github.com/go-courier/packagesx"
	"golang.org/x/tools/go/packages"
)

func logCost() func() {
	startedAt := time.Now()

	return func() {
		log.Printf("costs %s", color.GreenString("%0.0f ms", float64(time.Now().Sub(startedAt)/time.Millisecond)))
	}
}

type Generator interface {
	Output(cwd string)
}

func RunGenerator(createGenerator func(pkg *packagesx.Package) Generator) {
	defer logCost()()

	cwd, _ := os.Getwd()
	pkg, err := packagesx.Load(cwd)
	if err != nil {
		panic(err)
	}
	pkg.AllPackages = allPackagesByID(pkg.Package)

	g := createGenerator(pkg)
	g.Output(cwd)
}

func allPackagesByID(root *packages.Package) []*packages.Package {
	seen := map[string]*packages.Package{}
	var walk func(p *packages.Package)
	walk = func(p *packages.Package) {
		if _, ok := seen[p.ID]; ok {
			return
		}
		seen[p.ID] = p
		for _, dep := range p.Imports {
			walk(dep)
		}
	}
	walk(root)
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	list := make([]*packages.Package, 0, len(ids))
	for _, id := range ids {
		list = append(list, seen[id])
	}
	return list
}
