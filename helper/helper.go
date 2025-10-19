package helper

var version = "1.0.0" // unexported variable

var Appplication = "Belajar Go-Lang" // exported variable

func GetVersion() string {
	return version
}

func sayHello(name string) string {
	return "Hello " + name
}

func SayGoodbye(name string) string {
	return "Goodbye " + name
}
