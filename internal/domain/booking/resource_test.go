package booking_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func TestResource_DefaultCapacityOfOne(t *testing.T) {
	r, err := booking.NewResource(booking.NewResourceID(), "Salle Everest", 1)
	require.NoError(t, err)
	assert.Equal(t, "Salle Everest", r.Name())
	assert.Equal(t, 1, r.Capacity())
}

func TestResource_RejectsEmptyName(t *testing.T) {
	_, err := booking.NewResource(booking.NewResourceID(), "   ", 1)
	assert.ErrorIs(t, err, booking.ErrEmptyResourceName)
}

func TestResource_RejectsCapacityBelowOne(t *testing.T) {
	_, err := booking.NewResource(booking.NewResourceID(), "Salle", 0)
	assert.ErrorIs(t, err, booking.ErrInvalidResourceCapacity)
}
