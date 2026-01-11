//go:build tools
// +build tools

package tools

import (
	_ "github.com/oapi-codegen/oapi-codegen/v2/pkg/codegen"
	_ "google.golang.org/grpc"
	_ "google.golang.org/protobuf/types/pluginpb"
)
