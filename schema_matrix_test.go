package main

import (
	"testing"

	"github.com/duxweb/aula/aulatest"
)

func TestProjectSchema(t *testing.T) {
	t.Chdir(t.TempDir())
	aulatest.CheckSchema(t, projectModules)
}
