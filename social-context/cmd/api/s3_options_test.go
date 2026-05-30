package main

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestS3ClientOptionsFromEndpoint_ConfiguresLocalStackEndpoint(t *testing.T) {
	opts := s3.Options{}
	for _, apply := range s3ClientOptionsFromEndpoint("http://172.17.0.1:4566") {
		apply(&opts)
	}

	if opts.BaseEndpoint == nil || *opts.BaseEndpoint != "http://172.17.0.1:4566" {
		t.Fatalf("BaseEndpoint = %v, want http://172.17.0.1:4566", opts.BaseEndpoint)
	}
	if !opts.UsePathStyle {
		t.Fatal("UsePathStyle = false, want true")
	}
}

func TestS3ClientOptionsFromEndpoint_EmptyEndpointLeavesDefaults(t *testing.T) {
	options := s3ClientOptionsFromEndpoint("")
	if len(options) != 0 {
		t.Fatalf("len(options) = %d, want 0", len(options))
	}
}
