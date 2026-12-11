package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
)

// outputs are the values setup-terraform hands to later steps in the job, read
// with ${{ steps.<id>.outputs.<name> }}.
var outputs = []functionyaml.Output{
	{Name: "version", Type: "string", Description: "The exact Terraform version installed, such as 1.9.8, even when the version asked for was latest or a prefix."},
	{Name: "path", Type: "string", Description: "The directory holding the installed terraform binary."},
}

// installResult is what an install leaves for later steps.
type installResult struct {
	Version string
	Path    string
}

// setOutputs sets the outputs of an install that has a value. A run outside a
// job is not an error.
func setOutputs(ctx context.Context, client *sdk.Client, res installResult) error {
	if res.Version != "" {
		if err := setOutput(ctx, client, "version", res.Version); err != nil {
			return err
		}
	}
	if res.Path != "" {
		if err := setOutput(ctx, client, "path", res.Path); err != nil {
			return err
		}
	}
	return nil
}

func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}
