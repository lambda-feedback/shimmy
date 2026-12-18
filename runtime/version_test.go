package runtime

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// These freeze the µEd version contract callers rely on today. They use only
// MuEdIsVersionSupported and MuEdResolveVersion so they keep compiling as the
// version registry grows.

func TestMuEdVersion_010IsSupported(t *testing.T) {
	assert.True(t, MuEdIsVersionSupported("0.1.0"))
}

func TestMuEdVersion_UnknownIsNotSupported(t *testing.T) {
	for _, v := range []string{"", "0.0", "9.9.9", "0.1", "v0.1.0", "0.1.0 "} {
		assert.Falsef(t, MuEdIsVersionSupported(v), "version %q", v)
	}
}

func TestMuEdVersion_AbsentHeaderResolvesTo010(t *testing.T) {
	assert.Equal(t, "0.1.0", MuEdResolveVersion(""))
}

func TestMuEdVersion_SupportedResolvesToItself(t *testing.T) {
	assert.Equal(t, "0.1.0", MuEdResolveVersion("0.1.0"))
}
