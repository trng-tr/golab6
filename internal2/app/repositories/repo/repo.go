package repo

type Repository[O any] interface {
	Save(o *O) (*O, error)
	FindByID(id string) (*O, error)
	Update(o *O) (*O, error)
	Delete(id string) error
}
