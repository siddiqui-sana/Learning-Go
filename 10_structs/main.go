package main

import (
	"fmt"
	"time"
)

/*
Structs are used to create complex data strunctures in Go because we don't have concept of classes here.
order struct for example: An order on an e commerce platform.
Just like a class we can make instance of a struct too
So it facilitates object oriented programming in Go.

Just like an object has variables and behaviour, similarly we can attach behaviour(method) to a struct.
*/

/*How can we use constructor in Go:

We simply create a function to create the instance of the struct and return the address of the object created. See createOrder function below.
*/

// How to create a struct.
type order struct {
	id        string
	amount    float64
	status    string
	createdAt time.Time
	customer  customer //Concept of Embedded struct i.e struct inside a struct
}

type customer struct {
	name  string
	phone string
}

func createOrder(id string, amount float64, status string) *order { //*order means the return type is pointer of the instance of order struct.
	order := order{
		id:       id,
		amount:   amount,
		status:   status,
		customer: customer{},
	}
	return &order
}

// Syntax for attaching this function to the order struct. This o would refer to the struct object that would call this function.
func (o *order) updateStatus(s string) { //Make sure to recieve the pointer of the struct instance (by making *before the struct name) so you make the change in actual instance and not its copy.
	o.status = s //The struct automatically dereferences the pointer to object recieved to the actual object so no need to add * here to access the status field
}

func (o order) getAmount() float64 { //In case of getter function we don't keep the reciever type as *, only in the setter function that is mandatory
	return o.amount
}

//Sometimes there are struct that are only used ones, in that case we can create anonymous struct inside main and give them the value there only. See the language struct in main.

func main() {
	order1 := order{
		id:       "1",
		amount:   25.9,
		status:   "denied",
		customer: customer{"sana", "23435"},
	}

	language := struct { //Struct that wont need further instanciation
		name   string
		isUsed bool
	}{"golang", true}

	fmt.Println("language struct is:", language)

	fmt.Println("order1: ", order1)
	order1.createdAt = time.Now() //To add value to some field of struct.
	fmt.Println("order1: ", order1)
	orderStatus := order1.status //To fetch some field of the struct.
	fmt.Println("order status current is: ", orderStatus)

	order1.updateStatus("approved") //since the reciever type in the fucntion is pointer hence pointer to this instance will be passed to the funciton and hence this instance's value would be updated.
	fmt.Println("order status updated is: ", order1.status)
	fmt.Println("order amount is: ", order1.getAmount())

	order2 := createOrder("2", 500, "pending") //No need to dereference as the strunct is already doing that for us.

	fmt.Println("order 2 is: ", *order2)
	fmt.Println("order1's customer: ", order1.customer)

}
