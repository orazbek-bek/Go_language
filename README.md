# Assignment 1 – Go Basics

Author: Urazbek Bek, group SE-2512

One Go module with four packages: `library`, `shapes`, `company`, `bank`.
`main.go` shows a top-level menu and runs the chosen exercise.

## How to run

Requires Go 1.22 or newer.

```bash
cd assignment1
go run .
```

Checks before submitting:

```bash
gofmt -l .      # prints nothing if all files are formatted
go vet ./...    # reports nothing
```

## Project structure

```
assignment1/
├── go.mod            module github.com/astanaera04-ai/assignment1
├── main.go           top-level menu: 1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
├── library/
│   ├── library.go    Book, Library, NewLibrary, AddBook, BorrowBook, ReturnBook, ListAvailableBooks
│   └── menu.go       RunMenu – console loop (L7)
├── shapes/
│   └── shapes.go     Shape interface, Rectangle, Circle, Square, Triangle, Run
├── company/
│   └── company.go    Employee interface, FullTimeEmployee, PartTimeEmployee, Company, Run
├── bank/
│   ├── bank.go       Transaction, BankAccount, Deposit, Withdraw, GetBalance
│   └── menu.go       RunMenu – console loop (B6)
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Sample sessions

### Exercise 1 – Library

```
===== Assignment 1 – Go Basics =====
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
> 1

=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: Another
Author: Someone
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 2
ID: B1
Book borrowed.
> 2
ID: B1
Error: book B1 is already borrowed
> 4
No available books.
> 3
ID: B1
Book returned.
> 4
B1 | The Go Programming Language | Donovan
> 0
```

### Exercise 2 – Shapes

```
> 2

=== Shapes ===
Rectangle   area: 12.00     perimeter: 14.00
Circle      area: 3.14      perimeter: 6.28
Square      area: 4.00      perimeter: 8.00
Triangle    area: 6.00      perimeter: 12.00
```

### Exercise 3 – Company

```
> 3

=== Company ===
Error: employee with ID 2 already exists
Full-time | ID: 1 | Name: Aigerim | Monthly salary: 450000.00
Part-time | ID: 2 | Name: Daniyar | Rate: 3000.00/h | Hours: 60.0 | Pay: 180000.00
Full-time | ID: 3 | Name: Madina | Monthly salary: 520000.00
```

### Exercise 4 – Bank

```
> 4

=== Bank (KZ-0001, Urazbek Bek) ===
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 1
Amount: 100
Deposit successful.
> 2
Amount: 150
Error: insufficient funds: balance is 100.00
> 2
Amount: 40
Withdrawal successful.
> 3
Balance: 60.00
> 4
1. Deposit      100.00   balance after: 100.00
2. Withdraw      40.00   balance after: 60.00
> 0
```

(Menu headers that repeat after every action are left out above to keep it short.)
