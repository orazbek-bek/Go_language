# DECISIONS

## 1. Map in Library, slice in BankAccount

In `library/library.go` the `Library` struct keeps books in `map[string]Book` keyed by the book ID.
Every operation (`AddBook`, `BorrowBook`, `ReturnBook`) starts with "find the book with this ID",
and a map does that in one step: `b, exists := l.books[id]`. The same lookup also tells me whether the
ID is already taken, which is how `AddBook` returns "book with ID B1 already exists".
In `bank/bank.go` `BankAccount.Transactions` is a `[]Transaction`, because the history is a sequence:
order matters, there is no key, and I only ever append to the end and print from first to last.
If I swapped them, the library would need a loop over the whole slice to find one book and to check
duplicates, and the bank history would lose its order, because Go iterates a map in random order.

## 2. A method that needs a pointer receiver

`func (a *BankAccount) Deposit(amount float64) error` must have a pointer receiver.
With a value receiver `(a BankAccount)` the method gets a copy of the account: it would add to the
copy's `Balance` and append to the copy's `Transactions`, and the copy is thrown away when the method
returns. The menu would print "Deposit successful." but option 3 would still show `Balance: 0.00` and
the history would stay empty. I checked it by temporarily removing the `*`, depositing 100 in the menu
and seeing the balance stay 0; with the `*` back the balance is 100.00.
The same applies to `Withdraw`, and to `Library.AddBook`, which needs `*Library` from `NewLibrary()`.

## 3. How ListEmployees prints the right details

`Company` in `company/company.go` stores `map[uint64]Employee`, where `Employee` is an interface with
one method, `GetDetails() string`. Both `FullTimeEmployee` and `PartTimeEmployee` have their own
`GetDetails` method, so both satisfy the interface and can go into the same map.
`ListEmployees` only calls `c.employees[id].GetDetails()`. An interface value remembers its concrete
type, so Go calls the method of the real type at run time (dynamic dispatch): a full-time employee prints
the monthly salary and a part-time employee prints rate, hours and pay. `ListEmployees` never needs a
type switch, so adding a new employee type only needs a new struct with a `GetDetails` method.

## 4. Change request: list available books in the order they were added (not implemented)

A map has no order, and `ListAvailableBooks` currently sorts by ID, so I would add a slice to the
struct: `type Library struct { books map[string]Book; order []string }`.
`NewLibrary` would initialize `order` as an empty slice, and `AddBook` would do
`l.order = append(l.order, b.ID)` after a successful add (not when it returns the duplicate error).
`ListAvailableBooks` would loop over `l.order` instead of over the map, look up each ID in `l.books`,
and append the book if `!b.IsBorrowed`; the `sort.Slice` call would be removed.
I keep the map for fast lookup by ID, and the slice only stores the insertion order.
`BorrowBook` and `ReturnBook` do not change, because they do not add or remove books.

## 5. Checkpoint

Self-check (done on 18.12.2026 instead of a classmate review):

1. `go run .` starts, the top menu works, `go vet ./...` reports nothing – OK.
2. Library: adding B1 twice gives "book with ID B1 already exists"; borrowing B7 gives
   "book B7 not found" – OK.
3. Shapes: `Triangle{SideA: 3, SideB: 4, SideC: 5}` prints area 6.00 and perimeter 12.00 – OK.
4. Bank: a deposit of 0 and a withdrawal of 150 with balance 100 are both refused; the history shows
   only the two successful operations – OK.
5. Clearest name: `ListAvailableBooks` – it says exactly what it returns. Least clear name: `p` in
   `Triangle.Area` – a one-letter name does not say that it is the semi-perimeter from Heron's
   formula.

What I changed after the self-check: I renamed `p` to `semiPerimeter` in `Triangle.Area`
(`shapes/shapes.go`) and split the formula over several lines so it is easier to read. I ran
`go vet ./...` again and the 3-4-5 triangle still prints area 6.00 and perimeter 12.00.
