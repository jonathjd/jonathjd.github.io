---
title: "Contrasting Python and Go - lists, arrays, slices"
date: "2026-12-09"
description: "Diving into sequence type types"
tags: [programming", "python", "go", "arrays"]
draft: true
---

## The fan favorite data structure

Arrays are one of the foundational composite data structures we start working with when trying to do anything useful with a programming language. Often, they function as primitives to build up more complex data structures such as queues and stacks. Both Go and Python provide a couple different kinds of these composite types. In this article we will be taking a look at Python's list, tuple, and array types, along with Go's array and slice types.

## Arrays

We will begin with arrays, which have some similarities and differences in Go compared to Python. If you have only been using lists in your Python programs, you might be surprised to know that Python actually provides a C-style array in the standard library. This type is what Python defines as a **flat sequence**, or, a sequence that holds items of one simple type (e.g. a float).

```python
>>> import array
>>> float_array = array.array('d', [3.3, 1.2, 5.5])
>>> float_array
array('d', [3.3, 1.2, 5.5])
```

- The first parameter in the function call is the **typecode** or the kind of element this array will hold. 'd' represents a C double. For a complete list checkout the docs [here](https://docs.python.org/3.3/library/array.html). The second parameter is an iterable to create the array from.
- The iterable passed into the function doesn't necessarily need to contain all items of the typecode that was passed in so long as the items type can be converted appropriately.

```python
>>> import array
>>> float_array = array.array('d', [3, 1.2, 5.5])
>>> float_array
array('d', [3.0, 1.2, 5.5])
```

- If it cannot be converted a `TypeError` will be thrown.

```python
>>> array.array('d', [3, 1.2, 'f'])
Traceback (most recent call last):
  File "<python-input-4>", line 1, in <module>
    array.array('d', [3, 1.2, 'f'])
    ~~~~~~~~~~~^^^^^^^^^^^^^^^^^^^^
TypeError: must be real number, not str
```

In Go, the type of each element must match the declared type of the array.

```python
var arr = [3]int{1, 2, 3} // valid
var arr2 = [3]int{1, 2, '3'}  // compile time error
```

You can compare both Python and Go arrays with boolean conditional statements.

```python
>>> import array
>>>
>>> my_array = array.array('i', [1, 2, 3, 4])
>>> my_array_2 = array.array('i', [1, 2, 3, 4])
>>> if my_array == my_array_2:
...     print("success!")
'success!'
...
>>> my_array_2.remove(1)
>>> if my_array != my_array_2:
...     print("Arrays are not equal!")
'Arrays are not equal!'
```

```go
a1 := [3]int{1, 2, 3}
a2 := [3]int{1, 2, 3}
if a1 == a2 {
    fmt.Println("Success!")
}
// success!

a1[0] = 0 // a1 is now [0, 2, 3]
if a1 != a2 {
    fmt.Println("Arrays are not equal!")
}
// Arrays are not equal!
```

Go considers the size of an array to be a part of its type. This has a couple implications. 1. You cannot use a variable to specify the length of a Go array at runtime. It must be resolvable at compile time 2. You cannot write a function that works with any size array. This is in stark contrast to Python, where an array's type is determined only by its element type (its type code), not its length.

```python
>>> import array
...
... def add_arrays(a1: array.array[int], a2: array.array[int]):
...      return a1 + a2
...
... a1 = array.array('i', [1, 2])
... a2 = array.array('i', [5, 6, 7, 8])
...
... add_arrays(a1, a2)
array('i', [1, 2, 5, 6, 7, 8])
```
