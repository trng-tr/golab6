package impl

import (
	"errors"
	"fmt"
)

// RepositoryImpl generic struct to implement generic interface
type RepositoryImpl[O any] struct {
	data     map[string]*O
	getObjID func(*O) string // moyen de récupérer ID sur O
}

// NewRepositoryImpl generic constructor of generic struct
func NewRepositoryImpl[O any](getId func(*O) string) *RepositoryImpl[O] {
	return &RepositoryImpl[O]{
		data:     make(map[string]*O),
		getObjID: getId,
	}
}

// Save generic structure implements Repository interface
func (ri *RepositoryImpl[O]) Save(o *O) (*O, error) {
	if o == nil {
		return nil, errors.New("error Save: object is nil")
	}
	id := ri.getObjID(o)
	if id == "" {
		return nil, errors.New("error Save: id is empty")
	}
	ri.data[id] = o
	return o, nil
}

// FindByID generic structure implements Repository interface
func (ri *RepositoryImpl[O]) FindByID(id string) (*O, error) {
	if id == "" {
		return nil, errors.New("error FindByID: id is empty")
	}
	var o = ri.data[id]
	if o == nil {
		return nil, fmt.Errorf("error FindByID: object id %s not found", id)
	}
	return o, nil
}

// Update generic structure implements Repository interface
func (ri *RepositoryImpl[O]) Update(o *O) (*O, error) {
	if o == nil {
		return nil, errors.New("error Update: object is nil")
	}
	id := ri.getObjID(o)
	if oo := ri.data[id]; oo == nil {
		return nil, errors.New("error Update: object not found")
	}
	ri.data[id] = o
	return o, nil
}

// Delete generic structure implements Repository interface
func (ri *RepositoryImpl[O]) Delete(id string) error {
	if id == "" {
		return errors.New("error: id is empty")
	}
	var o = ri.data[id]
	if o == nil {
		return fmt.Errorf("error: object id %s not found", id)
	}
	delete(ri.data, id) //built in method that delete by key an object from map
	return nil
}
