
---

title: "Developing pygraphmodel - Part 2"
date: "2026-08-03"
description: "Motivation and tech stack."
tags: ["software", "python"]
draft: true
---

## Intro

Any good piece of software has set out to accomplish a goal and accomplish it *well*. `Pygraphmodel` will attempt to do the same. Before we write a single line of code we have to ask ourselves what we want this library to do, and just as importantly, NOT do. We also want to define what the goal of this particular endeavor is. Is it to build the next piece of enterprise software, or simply get something running?

## The Goal & scope

The goal of writing `pygraphmodel` is threefold.

1. To develop a Python library with an interface that makes defining graph models declarative and simple, modelled after the dataclass Python library.
2. To gain a deeper understanding of the Python data model and metaprogramming techniques.
3. To have fun.

What then, is the scope of this project based on these goals?

- A working, reasonably well tested, Python OGM interface.
- The ability to decorate classes.
- The ability to serialize class instances.
