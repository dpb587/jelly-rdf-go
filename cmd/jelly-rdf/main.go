package main

import (
	"github.com/dpb587/jelly-rdf-go/cmd/jelly-rdf/exportprotojsoncmd"
	"github.com/dpb587/jelly-rdf-go/cmd/jelly-rdf/exportprototextcmd"
	"github.com/dpb587/jelly-rdf-go/cmd/jelly-rdf/fromjellycmd"
	"github.com/dpb587/jelly-rdf-go/cmd/jelly-rdf/tojellycmd"
	"github.com/dpb587/jelly-rdf-go/jelly/jellyrdfio"
	"github.com/dpb587/rdfkit-go/cmd/rdfkit/cmdutil"
	"github.com/dpb587/rdfkit-go/rdfio"
	"github.com/spf13/cobra"
)

func main() {
	cmd := &cobra.Command{
		Use: "jelly-rdf",
	}

	app := &cmdutil.App{
		Registry: rdfio.Registry.Clone(
			jellyrdfio.PatchRegistry,
		),
	}

	cmd.AddCommand(
		exportprotojsoncmd.New(app),
		exportprototextcmd.New(app),
		fromjellycmd.New(app),
		tojellycmd.New(app),
	)

	if err := cmd.Execute(); err != nil {
		panic(err)
	}
}
