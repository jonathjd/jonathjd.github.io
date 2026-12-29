---
title: "Contrasting Python and Go - lists, arrays, slices"
date: "2026-12-30"
description: "Diving into sequence types"
tags: ["programming", "python", "go", "arrays"]
draft: false
---

<figure class="banner">
  <img src="/media/wooden-blocks-banner.jpg" alt="A structure made of wooden blocks resembling a house" />
  <figcaption>Photo by <a href="https://unsplash.com/@justmejuliee?utm_source=unsplash&amp;utm_medium=referral&amp;utm_content=creditCopyText">Julia Taubitz</a> on <a href="https://unsplash.com/photos/a-structure-made-of-wooden-blocks-resembling-a-house-tsNNVPkeTFA?utm_source=unsplash&amp;utm_medium=referral&amp;utm_content=creditCopyText">Unsplash</a></figcaption>
</figure>

## The fan favorite data structure

Arrays are one of the foundational composite data structures we start working with when trying to do anything useful with a programming language. Often, they function as primitives to build up more complex data structures such as queues and stacks. Both Go and Python provide a couple different kinds of these composite types. In this article we will be taking a look at Python's list and array types, along with Go's array and slice types.

## Arrays

We will begin with arrays, which have some similarities and differences in Go compared to Python. If you have only been using lists in your Python programs, you might be surprised to know that Python actually provides a C-style array in the standard library. This type is a **homogeneous sequence**, or a sequence that compactly stores basic values of one simple type (e.g. a float).

```python
>>> import array
>>> float_array = array.array('d', [3.3, 1.2, 5.5])
>>> float_array
array('d', [3.3, 1.2, 5.5])
```

- The first parameter in the function call is the **typecode** or the kind of element this array will hold. 'd' represents a C double. For a complete list check out the docs [here](https://docs.python.org/3/library/array.html). The second parameter is an iterable to create the array from.
- The iterable passed into the function doesn't necessarily need to contain all items of the typecode that was passed in so long as each item's type can be converted appropriately.

```python
>>> import array
>>> float_array = array.array('d', [3, 1.2, 5.5])
>>> float_array
array('d', [3.0, 1.2, 5.5])
```

- If it cannot be converted, a `TypeError` will be raised.

```python
>>> array.array('d', [3, 1.2, 'f'])
Traceback (most recent call last):
  File "<python-input-4>", line 1, in <module>
    array.array('d', [3, 1.2, 'f'])
    ~~~~~~~~~~~^^^^^^^^^^^^^^^^^^^^
TypeError: must be real number, not str
```

In Go, the type of each element must match the declared type of the array.

```go
var arr = [3]int{1, 2, 3}   // valid
var arr2 = [3]int{1, 2, "3"} // compile-time error
```

You can compare both Python and Go arrays with boolean conditional statements.

```python
>>> import array
>>>
>>> my_array = array.array('i', [1, 2, 3, 4])
>>> my_array_2 = array.array('i', [1, 2, 3, 4])
>>> if my_array == my_array_2:
...     print("success!")
success!
>>> my_array_2.remove(1)
>>> if my_array != my_array_2:
...     print("Arrays are not equal!")
Arrays are not equal!
```

```go
a1 := [3]int{1, 2, 3}
a2 := [3]int{1, 2, 3}
if a1 == a2 {
    fmt.Println("Success!")
}
// Success!

a1[0] = 0 // a1 is now [0, 2, 3]
if a1 != a2 {
    fmt.Println("Arrays are not equal!")
}
// Arrays are not equal!
```

Go considers the size of an array to be a part of its type. This has a couple implications. 1. You cannot use a variable to specify the length of a Go array at runtime. It must be resolvable at compile time. 2. You cannot write a function that works with any size array. This is in stark contrast to Python, where an array's type is determined only by its element type (its typecode), not its length.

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

## Slices and Lists

Slices are Go's equivalent to a list in Python. They are less rigid than arrays, but are not as flexible as Python lists.

Natively, Go slices cannot be compared to each other. For example, this would be a compile-time error:

```go
s1 := []int{1, 2, 3, 4}
s2 := []int{1, 2, 3, 4}

if s1 == s2 {
    fmt.Println("Slices are equal!")
} // compile-time error
```

You can only compare a slice with `nil`. To compare slices, you need to use the `Equal()` function in the `slices` package.

```go
import "slices"

s1 := []int{1, 2, 3, 4}
s2 := []int{1, 2, 3, 4}

if slices.Equal(s1, s2) {
    fmt.Println("Slices are equal!")
}
// Slices are equal!
```

In Python, lists can be compared with just about anything.

```python
s1 = [1, 2, 3, 4]
s2 = [1, 2, 3, 4]

if s1 == s2: print("Lists are equal!")
# Lists are equal!
```

## Capacity and memory allocation

In Python, the list data structure is represented as a few different C data structures in memory. Say you define a list like so:

```python
a = [1, 2, 3, 4]
```

The variable `a` is now referencing a *PyObject* in memory. This PyObject is a C struct that contains metadata about the list, but not the list itself.

<figure class="diagram">
  <img src="/media/python-list-pyobject.svg" alt="Variable a referencing a list PyObject C struct containing ob_refcnt, ob_type, ob_size, and ob_item." />
</figure>

The PyObject for a list contains the following metadata:

- `ob_refcnt`: The number of objects referencing this PyObject. This matters for garbage collection.
- `ob_type`: The type of the item the PyObject is representing.
- `ob_size`: The number of items in the list (in this case, 4).
- `ob_item`: A pointer to the C array of pointers referencing the list's items.

Because the PyObject we are discussing contains metadata for a list, `ob_item` contains a pointer to a C array in memory, instead of a single value. This C array contains pointers that point to the PyObject for each of the individual items in the list (`1`, `2`, `3`, and `4`).

<figure class="diagram">
  <img src="/media/python-list-c-array.svg" alt="The list PyObject's ob_item field pointing to a contiguous C array of four memory addresses, each pointing to a separate integer PyObject for 1, 2, 3, and 4." />
</figure>

When we append to the end of the list, provided there is no more capacity in the array, Python will dynamically re-allocate the array to a newly malloced block that is ~12.5% larger and update the `ob_item` pointer accordingly.

<figure class="diagram">
  <img src="/media/python-list-reallocation.svg" alt="PyObject updating ob_item from the old 4-slot C array to a newly allocated 8-slot C array with the existing pointers copied over and a new fifth pointer appended." />
</figure>

In Go, a slice is a data structure that makes use of an array under the hood and contains metadata about the array's length and capacity (similar to the PyObject struct). We can create a slice by using the `make()` function like below.

```go
v := make([]int, 3, 6)
      // slice, len, capacity
```

<figure class="diagram">
  <img src="/media/go-slice-structure.svg" alt="Go slice v with ptr, len 3, and cap 6 pointing to a 6-element underlying array storing int values directly." />
</figure>

Instead of the array holding references to the items in the list in memory, the array holds the actual values of the items themselves, eliminating a bit of overhead.

If we re-assign a portion of our slice and change some of the values, we will also be changing the values of the underlying array.

```go
v1 := []int{1, 2, 3, 4}
v2 := v1[1:3]

v2[0] = 0

fmt.Println(v2)
// [0 3]

fmt.Println(v1)
// [1 0 3 4]
```

We made another slice (`v2`) that was pointing to the same array in memory as the first one (`v1`), which caused us to mutate it when we reassigned index 0 of `v2`.

<figure class="diagram">
  <img src="/media/go-slice-shared-array.svg" alt="Two Go slices v1 and v2 pointing into the same underlying array [1, 2, 3, 4], with v2 starting at index 1 with length 2 and capacity 3." />
</figure>

To prevent a sliced slice from sharing the same underlying array as the original slice, use the `copy` built-in to copy the values of the original slice to a new slice.

This behavior is not the same in Python, as slicing a list creates a new PyObject that references the PyObjects of the items from the original list.

```python
>>> a = [1,2,3,4]
>>> b = a[1:3]
>>> b[0] = 100
>>> print(b)
[100, 3]
>>> print(a)
[1, 2, 3, 4]
>>>
```

<figure class="diagram">
  <img src="/media/python-list-slice-copy.svg" alt="Python lists a and b each having their own PyObject and C array of pointers, where b[0] = 100 points to a new int PyObject 100 while b[1] still points to 3 and a remains unchanged." />
</figure>

When a user appends to a slice that is at full capacity, the Go runtime allocates a new, larger underlying array and copies the existing elements over, similarly to Python. However, the new slice's capacity doubles if the current capacity is less than 256. Once a slice reaches a capacity of 256 or more, the growth factor smoothly tapers down toward 25% for larger slices.

## References

- Jon Bodner, [*Learning Go: An Idiomatic Approach to Real-World Go Programming*](https://a.co/d/0gWDSMoE)
- Luciano Ramalho, [*Fluent Python: Clear, Concise, and Effective Programming*](https://a.co/d/08rivi85)
- Jake VanderPlas, [Why Python is Slow: Looking Under the Hood](https://jakevdp.github.io/blog/2014/05/09/why-python-is-slow/)
- Andrew Gerrand, [Go Slices: usage and internals](https://go.dev/blog/slices-intro) (The Go Blog)
