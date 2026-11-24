package lib

type Thing struct{}

func (Thing) Method() string { return "method" }

func Run() string { return "run" }

func Other() string { return "other" }

var Value = 1

const Constant = 2
