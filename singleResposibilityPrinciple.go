package main

import (
	"fmt"
	"os"
	"strings"
)

type Journal struct {
	Entries []string
}

func newJouranl() *Journal{
	j:= Journal{}
	j.Entries = make([]string, 0)

	return &j
}

//implementing string interface
func (j * Journal) String() string { 
	return strings.Join(j.Entries, "\n")
}

func (j * Journal) AddEntry(entry string){
	j.Entries = append(j.Entries, entry)
	fmt.Printf("Added Entry: %s  \n", entry)
}

func (j * Journal) RemoveEntry(i int){
	fmt.Printf("Deleted Entry: %s  \n", j.Entries[i])
	j.Entries = append(j.Entries[:i], j.Entries[i+1:]...)
}

type Persistence struct {
}

func (p * Persistence) Save(fileName string, obj fmt.Stringer){  // journal implements Stringer interface
	err :=os.WriteFile(fileName, []byte(obj.String()), 0777)
	if err != nil {
		fmt.Printf("Error writing: %s", err.Error())
	} else{
		fmt.Println("Write to file Successful")
	}
}

func (p* Persistence) Load(fileName string){
	data, err :=os.ReadFile(fileName)
	if err != nil {
		fmt.Printf("Error reading file: %s", err.Error())
	} else{
		fmt.Println("Read to file Successful")
		fmt.Println(string(data))	
	}
}

func SRP(){
	myJoural:= newJouranl()

	myJoural.AddEntry("I am huungry")
	myJoural.AddEntry("I ate a bug, I guess")
	myJoural.AddEntry("Tantanntaadaaa")

	myJoural.RemoveEntry(0)

	p:= Persistence{}
	p.Save("myFirstJouranl.txt", myJoural)
	p.Load("myFirstJouranl.txt")

}

/*
OUTPUT:
PS E:\go-design-patterns> go run main.go
Added Entry: I am huungry  
Added Entry: I ate a bug, I guess  
Added Entry: Tantanntaadaaa  
Deleted Entry: I am huungry  
Write to file Successful
Read to file Successful
I ate a bug, I guess
Tantanntaadaaa
*/