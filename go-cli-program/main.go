package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

//Defines Task and is used to communicate to the json, just defines it doesn't change the variable.
// Doesn't armazenate values.
type Task struct {
	// go "readingvar taskList []Task	//json "reading"
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Status bool   `json:"status"`
}

//every taskList is a slice that follows the rules of Task struct. !!!
var taskList []Task


// the func main is reading and updating the json file.


var choice int
func main() {
    welcome()
    time.Sleep(300 * time.Millisecond)

    for {
        question()

        // The Robust Menu Scanner
        _, err := fmt.Scan(&choice)
        if err != nil {
            fmt.Println("\n⚠️ Please enter a number (1-5)!")
            // This clears the "garbage" (letters/symbols) from the buffer
            var dump string
            fmt.Scanln(&dump)
            continue // Restarts the loop to show the question again
        }

        switch choice {
        case 1:
            fmt.Print("\n\nEnter the task you'd like to add: ")
            Add()
        case 2:
            fmt.Println("Delete option chosen.")
            Delete()
        case 3:
            fmt.Println("Adolf Hitler. . .")
            Adaufo()
        case 4:
            listTasks()
        case 5:
            help()
        default:
            fmt.Println("Invalid choice, try again!\nTry --help to see commands.")
            time.Sleep(1 * time.Second)
        }
    }
}

func Adaufo() {
fmt.Println("⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣠⢀⡠⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣠⣶⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣶⣄⠀")
fmt.Println("⠀⠀⠀⠀⠀⠀⠀⠀⠀⠤⣀⣠⣠⣤⣴⣴⣠⡀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣼⣿⣿⣿⢿⣿⣟⣿⣿⣻⣿⣟⡿⠿⢯⡿⠿⢿⣽⣿⣿⣻⣿⢿⣻⣿⣿⢿⣿⣧")
fmt.Println("⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣛⣿⣿⣿⣿⣿⣿⣿⣷⣦⡄⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⡿⣿⣿⣿⣻⣿⠿⠛⠉⠀⠀⢀⣴⣷⣀⠀⠀⠉⠛⠿⣿⣿⣿⣿⣻⣿⣿⣿")
fmt.Println("⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠞⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡆⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⣿⣿⣿⣽⠟⠁⠀⠀⠀⢀⣴⣿⣿⣿⠟⠁⠀⡀⠀⠀⠈⠻⣿⣽⣿⡿⣟⣿")
fmt.Println("⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢠⣿⣿⣿⣿⠿⣿⠿⡿⢿⡿⣿⡀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⡿⣷⣿⠃⠀⠀⠀⢀⣴⣿⣿⣿⠟⠁⠀⠀⣠⣷⣄⠀⠀⠀⠘⣿⣿⣿⣿⣿")
fmt.Println("⠀⠀⠀⠀⠀⠀⠠⢄⡀⢈⣼⣿⣿⣿⠖⣊⣁⣁⢀⣾⠀⢀⠅⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⣿⣿⠃⠀⡀⠀⠘⢿⣿⣿⣿⣅⠀⠀⣠⣾⣿⣿⣿⣷⣄⠀⠀⠘⣿⣷⣿⣿")
fmt.Println("⠀⠀⠀⠀⠀⠘⠴⠆⢠⡘⡱⣟⣿⣿⣿⣿⣾⣷⣿⣿⣿⣿⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⣽⡟⠀⢠⣧⡀⠀⠀⠙⢿⣿⣿⣷⣾⣿⣿⡿⠻⣿⣿⣿⣷⣄⠀⢹⣿⣿⣻")
fmt.Println("⠀⠀⠀⠀⠀⠀⠢⣺⣈⡀⡰⣃⣜⣻⡽⣿⡿⠃⠛⠋⠛⢻⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⣿⡇⠰⣿⣿⣿⣦⡀⠀⠀⣹⣿⣿⣿⣿⣏⠀⠀⠈⠻⣿⣿⣿⡗⢸⣿⣿⣿")
fmt.Println("⠀⠀⠀⠀⠀⠀⠀⠈⠉⠀⠡⣋⠾⣞⣿⣿⣯⡇⠀⠀⠀⣹⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⣾⣧⠀⠈⢻⣿⣿⣿⣦⣾⣿⣿⡿⢿⣿⣿⣷⣄⠀⠀⠈⠻⠃⠀⣸⣿⣿⣽")
fmt.Println("⠀⠀⠀⠀⠀⠀⠀⠀⡀⡆⠁⠐⠘⠿⠿⣻⣧⣴⡶⣶⢮⠇⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⡿⣿⡄⠀⠀⠈⢻⣿⣿⣿⡿⠋⠀⠀⢙⣿⣿⣿⣷⡄⠀⠀⠀⢠⣿⣿⣿⣿")
fmt.Println("⠀⠀⠀⠀⠀⠀⢀⠠⢁⣧⠠⡀⠐⠰⠒⠫⢿⣿⣧⣯⣼⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⣿⣿⣿⡄⠀⠀⠀⠈⠿⠋⠀⠀⢀⣴⣿⣿⣿⠿⠃⠀⠀⠀⢠⣿⣿⣿⣟⣿")
fmt.Println("⠀⠀⠀⠀⠀⠀⠈⢿⣦⣟⣣⠤⣔⢀⠠⠀⠀⠉⠙⠛⠃⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⣿⣾⣿⣿⣦⡀⠀⠀⠀⠀⠀⣴⣿⣿⣿⡟⠋⠀⠀⠀⢀⣴⣿⣿⣿⡿⣿⣿")
fmt.Println("⠀⠀⠀⠀⢀⠠⢔⢀⠈⢻⣿⣷⣾⣬⣗⠵⣄⣦⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⣟⣿⣷⣿⣿⣿⣷⣤⣀⠀⠀⠈⠻⡟⠋⠀⠀⣀⣤⣾⣿⣿⣿⣿⡿⣿⣿⣿")
fmt.Println("⠀⣀⡤⢦⡑⠰⡚⡬⢡⡖⣩⠻⣿⣿⣿⣷⠚⣿⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢻⣿⣿⢿⣻⣿⣯⣿⣿⣿⣿⣿⣿⣶⣶⣶⣶⣾⣿⣿⣿⣿⣿⣿⣻⣷⣿⣿⣟⡏")
fmt.Println("⣿⣭⣶⣻⠷⢨⠑⣗⣣⣽⡹⢦⡙⢿⣿⡇⢸⢹⣡⡀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠙⠿⢿⣿⡿⣿⣿⣷⣿⢿⣿⢿⣿⡿⣿⣿⡿⣿⣿⣟⣯⣷⣿⣿⣿⣻⠯⠋⠀")
	fmt.Println(`Wenn sich die Gefahr, die von den Juden heute ausgeht, in der unbestreitbaren
	Abneigung gegen sie äußert, die ein großer Teil unseres Volkes empfindet, so liegt die Ursache dieser Abneigung
	im Großen und Ganzen nicht in der klaren Erkenntnis der verderblichen
	Wirkung der Juden im Allgemeinen auf unser Volk, sei sie nun bewusst oder
	unbewusst, sie entspringt hauptsächlich persönlichen Beziehungen und dem
	Eindruck, den der einzelne Jude hinterlässt, der fast ausnahmslos
	ungünstig ist. Der Antisemitismus erhält dadurch nur allzu leicht den Charakter
	einer Gefühlsäußerung. Doch das ist falsch. Der Antisemitismus als politische
	Bewegung darf und kann nicht durch emotionale Kriterien bestimmt werden, sondern nur durch
	die Anerkennung von Tatsachen. Die Tatsachen sind folgende
	Übersetzt mit`)
	time.Sleep(5 * time.Second)
}

func question() {
    fmt.Print("\nWhat would you like to do?:")
    fmt.Print("\n1 = ADD")
    fmt.Print("\n2 = DELETE")
    fmt.Print("\n4 = LS")
	fmt.Print("\n3 = ADOLF-HITLER")
    fmt.Print("\n5 = HELP\n") // Changed to Help since 1 is already Add
    fmt.Print("\n> ")
}

func listTasks(){
	fmt.Printf("\n\n--- YOUR TASKS ---\n")
	for _, t := range taskList  {
		fmt.Println(t.ID,"-", t.Title)
		time.Sleep(300 * time.Millisecond)
	}
}

func Add() {
    // 1. Create a reader pointing to Standard Input (keyboard)
    reader := bufio.NewReader(os.Stdin)

    // 2. Read until the user hits Enter. 
    // This handles spaces and full sentences perfectly.
    name, _ := reader.ReadString('\n')

    // 3. Remove the invisible '\n' at the end so your 
    // task list doesn't have weird empty lines.
    name = strings.TrimSpace(name)

    // 4. Validation: Don't add empty tasks if the user just hits Enter
    if name == "" {
        fmt.Println("⚠️ Task title cannot be empty!")
        return
    }

    newTask := Task{
        ID:     len(taskList) + 1,
        Title:  name,
        Status: false,
    }
    
    taskList = append(taskList, newTask)
    
    thinking()
    fmt.Printf("Task '%s' Added Com Sucesso!\n", name)
    time.Sleep(700 * time.Millisecond)
}
func Delete() {
    var idToDelete int
    fmt.Print("Enter the ID of the task to delete: ")

    // 1. Scan the input and check if it's a valid number
    n, err := fmt.Scanln(&idToDelete)

    // 2. If user just hits Enter (n=0) or types letters/spaces (err != nil)
    if n == 0 || err != nil {
        fmt.Println("⚠️ Invalid input! Please enter a valid numeric ID.")
        
        // This clears the "trash" out of the buffer so the menu doesn't break
        var discard string
        fmt.Scanln(&discard) 
        return 
    }

    // 3. If it's a valid number, look for it in the list
    for i, t := range taskList {
        if t.ID == idToDelete {
            taskList = append(taskList[:i], taskList[i+1:]...)
            thinking()
            fmt.Printf("\nTask %d Deleted\n", idToDelete)
            return 
        }
    }

    // 4. If the loop finishes and nothing was found
    thinking()
    fmt.Println("\nTask ID not found!")
}

func taskStatus(updateStatus int){

}

func help(){
	fmt.Println("\n\n-- Help Function Activated --\n\nIndex = '1' in: '1 - yourTask'\n\nI'm not doing a full help command man...")
	time.Sleep(3 * time.Second)
}

func thinking(){
	fmt.Print("\n. ")
	time.Sleep( 100 * time.Millisecond)
		fmt.Print(". ")
	time.Sleep( 100 * time.Millisecond)
		fmt.Print(".\n")
	time.Sleep( 100 * time.Millisecond)
}

func welcome() {
    var welcomeLetters = []string{"  W", "  E", "  L", "  C", "  O", "  M", "  E"}
    
    // Snappy 200ms delay for each step
    fmt.Println(strings.Join(welcomeLetters[:1], ""))
    time.Sleep(200 * time.Millisecond)
    
    fmt.Println(strings.Join(welcomeLetters[:2], ""))
    time.Sleep(200 * time.Millisecond)
    
    fmt.Println(strings.Join(welcomeLetters[:3], ""))
    time.Sleep(200 * time.Millisecond)
    
    fmt.Println(strings.Join(welcomeLetters[:4], ""))
    time.Sleep(200 * time.Millisecond)
    
    fmt.Println(strings.Join(welcomeLetters[:5], ""))
    time.Sleep(200 * time.Millisecond)
    
    fmt.Println(strings.Join(welcomeLetters[:6], ""))
    time.Sleep(200 * time.Millisecond)
    
    fmt.Println(strings.Join(welcomeLetters[:7], ""))
    time.Sleep(200 * time.Millisecond)
}