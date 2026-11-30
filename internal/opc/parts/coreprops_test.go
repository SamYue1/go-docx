package parts_test

import (
	"testing"

	"github.com/SamYue1/go-docx/internal/opc"
	"github.com/SamYue1/go-docx/internal/opc/parts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDescribeCorePropertiesPart(t *testing.T) {
	t.Run("it_targets_the_core_properties_partname", func(t *testing.T) {
		pkg := opc.NewOpcPackage()
		cp := parts.NewCorePropertiesPart(pkg)

		require.NotNil(t, cp)
		assert.Equal(t, opc.PackURI("/docProps/core.xml"), cp.Partname())
		assert.Equal(t, opc.CT_OPC_CORE_PROPERTIES, cp.ContentType())
	})

	t.Run("it_exposes_read_write_core_properties", func(t *testing.T) {
		pkg := opc.NewOpcPackage()
		cp := parts.NewCorePropertiesPart(pkg)

		props := cp.CoreProperties()
		require.NotNil(t, props)
		props.SetTitle("A Title")
		props.SetAuthor("An Author")

		// The accessor must read back through the same backing element.
		again := cp.CoreProperties()
		assert.Equal(t, "A Title", again.Title())
		assert.Equal(t, "An Author", again.Author())
	})

	t.Run("it_ships_the_template_core_properties", func(t *testing.T) {
		pkg := opc.NewOpcPackage()
		cp := parts.NewCorePropertiesPart(pkg)

		// NewCorePropertiesPart starts from the default core-properties
		// element, so title "Word Document" is present; author is not.
		props := cp.CoreProperties()
		assert.Equal(t, "Word Document", props.Title())
		assert.Empty(t, props.Author())
	})
}

func TestDescribeDefaultCoreProperties(t *testing.T) {
	t.Run("it_applies_document_defaults", func(t *testing.T) {
		pkg := opc.NewOpcPackage()
		cp := parts.DefaultCoreProperties(pkg)
		require.NotNil(t, cp)

		props := cp.CoreProperties()
		assert.Equal(t, "Word Document", props.Title())
		assert.Equal(t, "go-docx", props.LastModifiedBy())
		assert.Equal(t, "1", props.Revision())
	})

	t.Run("it_sets_a_modification_timestamp", func(t *testing.T) {
		pkg := opc.NewOpcPackage()
		cp := parts.DefaultCoreProperties(pkg)

		modified := cp.CoreProperties().Modified()
		assert.False(t, modified.IsZero())
	})
}
