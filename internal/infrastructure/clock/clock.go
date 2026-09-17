// Package clock fournit les adapters sortants du port booking.Clock.
package clock

import "time"

// System est l'horloge systeme reelle (production). Premiere implementation
// du port Clock, aux cotes de Fixed (tests).
type System struct{}

func NewSystem() System { return System{} }

func (System) Now() time.Time { return time.Now() }

// Fixed est une horloge FIGEE (et avancable), pour des tests deterministes.
//
// Grace a elle, on teste l'expiration, les penalites d'annulation, le passe/
// futur... sans jamais dependre de l'heure reelle.
type Fixed struct {
	now time.Time
}

func NewFixed(now time.Time) *Fixed {
	return &Fixed{now: now}
}

func (c *Fixed) Now() time.Time { return c.now }

func (c *Fixed) SetTo(now time.Time) { c.now = now }

func (c *Fixed) Advance(d time.Duration) { c.now = c.now.Add(d) }
