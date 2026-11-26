package gpstring

type String struct{}

func NewString() (*String, error) {

	return &String{}, nil
}

func (that *String) Capitalize(str string) string {

	return Capitalize(str)
}
