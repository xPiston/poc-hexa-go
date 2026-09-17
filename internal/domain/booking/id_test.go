package booking_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func TestBookingID_GenerateProducesValidUUIDv4(t *testing.T) {
	id := booking.NewBookingID()
	assert.Regexp(t, `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`, id.String())
}

func TestBookingID_GenerateProducesUniqueValues(t *testing.T) {
	assert.NotEqual(t, booking.NewBookingID(), booking.NewBookingID())
}

func TestBookingID_ParseAcceptsValidUUID(t *testing.T) {
	uuid := "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	id, err := booking.ParseBookingID(uuid)
	require.NoError(t, err)
	assert.Equal(t, uuid, id.String())
}

func TestBookingID_ParseRejectsInvalidUUID(t *testing.T) {
	_, err := booking.ParseBookingID("not-a-uuid")
	assert.ErrorAs(t, err, &booking.InvalidIdentifierError{})
}

func TestBookingID_EqualityIsValueBased(t *testing.T) {
	uuid := "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	a, err := booking.ParseBookingID(uuid)
	require.NoError(t, err)
	b, err := booking.ParseBookingID(uuid)
	require.NoError(t, err)
	assert.Equal(t, a, b)
}

// Meme chaine UUID, mais types differents (BookingID vs ResourceID) -> le
// compilateur Go interdit deja de les comparer directement : c'est la
// type-safety recherchee, verifiee ici a la compilation plutot qu'a l'execution.
func TestBookingID_DifferentTypesAreNotInterchangeable(t *testing.T) {
	uuid := "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	bookingID, err := booking.ParseBookingID(uuid)
	require.NoError(t, err)
	resourceID, err := booking.ParseResourceID(uuid)
	require.NoError(t, err)

	assert.Equal(t, uuid, bookingID.String())
	assert.Equal(t, uuid, resourceID.String())
	// bookingID == resourceID ne compile pas : types incompatibles (BookingID vs ResourceID).
}
