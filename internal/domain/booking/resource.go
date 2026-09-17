package booking

import (
	"errors"
	"strings"
)

// ErrEmptyResourceName et ErrInvalidResourceCapacity sont des erreurs
// d'invariant simple (pas de code HTTP dedie necessaire : une Resource
// n'est jamais creee depuis une requete utilisateur dans ce POC, seulement
// depuis les donnees de demo).
var (
	ErrEmptyResourceName       = errors.New("le nom de la ressource ne peut pas etre vide")
	ErrInvalidResourceCapacity = errors.New("la capacite d'une ressource doit etre >= 1")
)

// Resource est une ressource reservable (salle, praticien, materiel...).
// Entite de reference.
//
// Capacity = nombre de reservations confirmees pouvant coexister sur des
// creneaux qui se chevauchent. Une salle de reunion classique a une capacite
// de 1 ; un court de tennis partageable, une piscine, etc. peuvent avoir N.
// Ce parametre garde le domaine GENERIQUE (l'un des objectifs du POC).
type Resource struct {
	id       ResourceID
	name     string
	capacity int
}

func NewResource(id ResourceID, name string, capacity int) (*Resource, error) {
	if strings.TrimSpace(name) == "" {
		return nil, ErrEmptyResourceName
	}
	if capacity < 1 {
		return nil, ErrInvalidResourceCapacity
	}
	return &Resource{id: id, name: name, capacity: capacity}, nil
}

func (r *Resource) ID() ResourceID { return r.id }
func (r *Resource) Name() string   { return r.name }
func (r *Resource) Capacity() int  { return r.capacity }
