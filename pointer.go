package main

import "fmt"

type Student struct {
	Name  string
	Age   int
	Grade string
}

func SetNameStudent(student Student, name string) {
	fmt.Println("Inside SetNameStudent Function Before Change:", student)
	student.Name = name
	fmt.Println("Inside SetNameStudent Function After Change:", student)
}

func SetNameStudentPointer(student *Student, name string) {
	fmt.Println("Inside SetNameStudentPointer Function Before Change:", *student)	
	student.Name = name
	fmt.Println("Inside SetNameStudentPointer Function After Change:", *student)
}

func main() {
	// Pointer operator &
	student := Student{"Akhmad Wildan", 20, "A"}
	student2 := &student

	student2.Name = "Alipul"

	fmt.Println(student)
	fmt.Println(student2)


	// Dereference operator *	var student3 = Student{"Wildan", 21, "B"}
	student2 = &Student{"Kaluna", 22, "B"} // Yang berubah hanya student2, student tetap
	fmt.Println("========================= POINTER & Operator =========================")
	fmt.Println("Student: ",student)
	fmt.Println("Student2: ",student2)

	

	var student3 = Student{"Wildan", 21, "B"}
	student4 := &student3

	student4.Age = 23

	*student4 = Student{"Ucup", 24, "C"} // Student3 dan student4 berubah

	fmt.Println("========================= DEREFERENCE * Operator =========================")
	fmt.Println("Student3: ",student3)
	fmt.Println("Student4: ",student4)


	fmt.Println("===================================== New() Function =====================================")
	var student5 = new(Student)
	student5.Name = "Dudung"
	student5.Age = 25
	student5.Grade = "D"

	student6 := student5
	student6.Name = "Udin"

	// student5 dan student6 berubah karena merujuk ke alamat memori yang sama
	fmt.Println("Student5: ",student5)
	fmt.Println("Student6: ",student6)


	fmt.Println("===================================== Function with Pointer =====================================")
	var student7 = Student{"Bambang", 26, "E"}
	fmt.Println("Before SetNameStudent Call:", student7)
	SetNameStudent(student7, "Sukijan")
	fmt.Println("After SetNameStudent Call:", student7)

	fmt.Println("---------------------------------------------------")

	var student8 = Student{"Siti", 27, "F"}
	fmt.Println("Before SetNameStudentPointer Call:", student8)
	SetNameStudentPointer(&student8, "Aisyah")
	fmt.Println("After SetNameStudentPointer Call:", student8)

}