package main

import (
	"context"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk/sdktest"
)

func TestSetOutputs(t *testing.T) {
	cases := []struct {
		name string
		res  installResult
		want map[string]any
	}{
		{
			name: "installed",
			res:  installResult{Version: "1.9.8", Path: "/home/circleci/.cache/terraform"},
			want: map[string]any{"version": "1.9.8", "path": "/home/circleci/.cache/terraform"},
		},
		{
			name: "nothing to set",
			want: map[string]any{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := sdktest.NewServer(t)
			assert.NilError(t, setOutputs(context.Background(), srv.Client(), tc.res))
			assert.Check(t, cmp.DeepEqual(srv.Outputs(), tc.want))
		})
	}
}

func TestOutputsAreValid(t *testing.T) {
	err := functionyaml.Validate(functionyaml.Descriptor{Name: "setup-terraform", Outputs: outputs})
	assert.NilError(t, err)
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := sdktest.NewServer(t)
	srv.RefuseOutputs()

	err := setOutput(context.Background(), srv.Client(), outputs[0].Name, "value")
	assert.NilError(t, err)
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}
