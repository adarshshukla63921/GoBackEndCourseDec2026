# Packages in GO

A begginers guide to packages in Go. 

## What are packages ?

Every go program is made of packages. They begin execution in the main package.

A pacakge is a collection source `.go` files in a directory that are compiled together. Pacakge organize code, control visibility and allow code reusability.

`main` is the executable pacakge. Others are library. 

## Creating your own package

1) Create `go.mod` file in your root. 
2) Create directory and then write go files.
3) use `main` directory, to create main.go and use exported functions and variables in other packages.