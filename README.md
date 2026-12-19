# Assignment 1 – Go Basics

Four small packages behind one console menu: `library`, `shapes`, `company`, `bank`.

## How to run

Run from the `assignment1` folder (Go 1.26 or newer):

```
go run .
```

## Sample sessions

Library and company entries are stored in maps, so their order in lists can change between runs.
The menu header is printed before every choice; it is shown once here to keep the samples short.

### 1. Library

```
=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: x
Author: y
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 2
ID: B1
Book borrowed.
> 4
No available books.
```

### 2. Shapes

```
=== Shapes ===
Rectangle area: 12.00  perimeter: 14.00
Circle    area: 3.14  perimeter: 6.28
Square    area: 4.00  perimeter: 8.00
Triangle  area: 6.00  perimeter: 12.00
```

### 3. Company

The error is expected: the demo tries to add an employee with a duplicate ID.

```
=== Company ===
Error: employee with ID 2 already exists
[1] Aliya, full-time, monthly salary: 450000.00
[2] Aldiyar, part-time, hourly rate: 2500.00, hours worked: 60.0
```

### 4. Bank

```
=== Bank: KZ-0001, Amir Kadylbek ===
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount: 0
Error: amount must be greater than 0
> 1
Amount: 100
Deposit accepted.
> 2
Amount: 150
Error: insufficient funds: balance is 100.00
> 2
Amount: 40
Withdrawal accepted.
> 3
Balance: 60.00
> 4
1. Deposit: 100.00
2. Withdrawal: 40.00
```