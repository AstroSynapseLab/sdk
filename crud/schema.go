package crud

type ORM interface {
	Create() error
	Read() error
	Update() error
	Delete() error
}
