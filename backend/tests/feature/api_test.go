package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheAPIHealthEndpointRespondsOK(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/health").AssertOK()
}
