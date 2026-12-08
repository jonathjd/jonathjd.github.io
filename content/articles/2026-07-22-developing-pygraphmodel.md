---
title: "Developing pygraphmodel - Part 1"
date: "2026-08-16"
description: "Motivation and tech stack."
tags: ["software", "python"]
draft: true
---

## Intro

So much has changed since I wrote my last article. I have a new job, moved, LLMs are actually useful with programming, I use Neovim exclusively now (Lazyvim distro), I had my second child a day after starting my new job (well, my wife did). After taking a little time to ramp up with my new team, settle into our new home, and figure out how to communicate to our 2 year old that his brother is a living being and not a toy, I sat down to think about what I wanted to write.

The issue I keep running into is I have a fairly diverse set of interests, but a limited amount of time. The topics I want to write about require months of research to understand, and even longer to distill into a palatable article. I would like to write about

- **Systems Programming**: The programming language [Odin](https://odin-lang.org/) caught my eye a couple months back and has me intrigued. It looks approachable, and the syntax isn't horribly terse which is great.
- **Go**: I've written about Go before and have a cursory familiarity, but want to get into the weeds.
- **Operating Systems/Computer Architecture**: The more I've learned about how computers work and what goes on under the hood the better I've been able to solve problems at my job and reason about software.
- **Linear Algebra**: I've always enjoyed math, specifically Linear Algebra. But, I don't know it as well as I would like.
- **Python**: Python has always been near and dear to me, although I think most of its use cases will be abstracted away by LLMs. Similar to how HTML has largely been abstracted away in many web apps today.
- **Cancer and Organ Health Biology**: I currently work for a diagnostics company and have many family members who would benefit greatly from my work there.

As you can see, there are a fairly diverse set of meaty topics I want to learn. However, I think it's fitting that I start on a small Python library *pygraphmodel*.

## Motivation for pygraphmodel

There exist Python libraries that help represent and interact with relational databases using objects instead of raw SQL. These are referred to as "Object-Relational Mappers" (ORMs). A good example is [SQLAlchemy](https://www.sqlalchemy.org/) which allows you to define classes that represent tables.

```python
class User(Base):
    __tablename__ = "users"
    id = Column(Integer, primary_key=True)
    name = Column(String)

    posts = relationship("Post", back_populates="author")


class Post(Base):
    __tablename__ = "posts"
    id = Column(Integer, primary_key=True)
    title = Column(String)
    user_id = Column(Integer, ForeignKey("users.id"))

    author = relationship("User", back_populates="posts")
```

You can then create entries within each respective database.

```python
alice = User(name="Alice")
post1 = Post(title="First post", author=alice)
post2 = Post(title="Second post", author=alice)
```

You can also filter users based on the entities that have been created.

```python
# query
user = session.query(User).filter_by(name="Alice").first()
```

Some people love this because you don't ever have to leave Python. Some hate it because your code can drift from the actual underlying schema of the database. In aggregate, ORMs are great for relational databases because relational databases fit into these logical set type entities that developers are familiar with (database -> table -> column -> row). Plus there are very mature and popular libraries that can hold tabular data and make transformations straight-forward before ingestion like [Pandas](https://pandas.pydata.org/) and [Polars](https://pola.rs/).

For graphs, there aren't as many options. This is partly because there is less of a demand for ORMs (ahem, OGMs - Object-*Graph* Mappers) to aid in connecting with graph databases because there are simply fewer graphs in production than relational databases, and the ones that are in production normally aren't as load-bearing to external systems. The goal is to get the data into the graph, then perform any transformations you might need via in-memory projections. Another reason is that there is less standardization of query syntax and database engine behavior. Labeled property graphs like [Neo4j](https://neo4j.com/) are likely going to use some variant of the OpenCypher dialect. But you also have a whole class of graph-adjacent databases that use the Resource Description Framework (RDF), which uses a different data model entirely.

Not to mention that within labeled property graphs and graphs writ large, you can have properties on edges and nodes, bidirectional or directed edges, multiple different kinds of edges between the same node types. I digress. In summary, graphs are more varied. For labeled property graphs, the main Python OGM library is [neomodel](https://github.com/neo4j-contrib/neomodel), which does a good job at tackling these problems, but even still the weirdness of graphs peeks its ugly head through. Let's convert our SQLAlchemy example into neomodel as an example.

```python
class Post(StructuredNode):
    uid = UniqueIdProperty()
    title = StringProperty(required=True)

    # incoming WROTE relationship
    author = RelationshipFrom("User", "WROTE")


class User(StructuredNode):
    uid = UniqueIdProperty()
    name = StringProperty(unique_index=True)

    # outgoing WROTE relationship
    posts = RelationshipTo(Post, "WROTE")
```

Already, a couple of things stand out. Because the `User` class hasn't been defined yet, the forward reference has to be resolved, and it has to be written with quotes within the `RelationshipFrom` constructor as opposed to the `Post` reference without quotes in the `RelationshipTo` constructor call. Also, you have to import and inherit from the `StructuredNode` class, and while LSPs can help with this, it may be difficult to know the full array of classes that are available to you from neomodel. To be clear, none of these are deal breakers or a huge deal. The neomodel team very likely wrote this as well as it could possibly be written, and this is likely just a function of Python + graph weirdness. But this seems like a great learning opportunity.

## The interface

Imagine something like so.

```python
@node
class User:
  uid: str
  name: str
```

The user explicitly labels the class as a node with a decorator (similar to `@dataclass`), the class fields function as the node properties annotated with standard Python types, and the class itself serves as the node label. Further, we can fold in merge keys and indexes via functions.

```python
@node
class User:
  uid: str = property_field(index=True, merge_key=True, default_factory=uuid4)
  name: str
```

We could also add relationships as another property in the class.

```python
@node
class User:
  uid: str = property_field(index=True, merge_key=True, default_factory=uuid4)
  name: str
  posts: list['Post'] = edge(relationship="Wrote")


@node
class Post:
  uid: str = property_field(index=True, merge_key=True, default_factory=uuid4)
  title: str
  content: str


@relationship
class Wrote:
  uid: str
  date: datetime = property_field(index=True, default_factory=datetime.utcnow)
```

There are many more features we could add, but this interface looks like a worthy target to code towards (in my opinion). Let's move on to the tech stack.

## Technologies

I have shiny object syndrome (SOS), I'll admit it. As soon as a new technology gets a modicum of hype, I'm the first sucker to give it a try. With that said, I need to give this an honest effort and use a tech stack that is reliable and supported.

- **Python**: Pretty self-explanatory, this is a Python package.
- **uv**: At this point, uv is quickly becoming the industry standard for package management.
- **Poe the Poet**: I was introduced to [Poe the poet](https://poethepoet.natn.io/index.html) at my current job and think it makes sense as a task runner. It's simple and can plug straight into my `pyproject.toml` file. I wanted to go with [justfiles](https://github.com/casey/just), but I'm trying to minimize the number of external dependencies I introduce.
- **ty**: Fast type checker. Mypy is kinda lame and slow and just overall a buzzkill (my SOS coming through).
- **ruff**: Linting and formatting. This is also becoming an industry standard as well.

I think that's pretty much it. This isn't going to be a huge library and honestly should not take too long (famous last words). I think the main challenges will be maintaining the different pointers between nodes, maintaining interoperability with Neo4j's driver, and resolving class hierarchy MRO appropriately. In addition to the usual testing cycle, I will be testing the library ergonomics on a personal project I have- [omnibus](https://github.com/jonathjd/omnibus-pipeline/tree/main) where I have some models I defined with dataclasses.

This has been long overdue. I want to move on to different languages, different problems, and different work, but feel as though I need to give Python a good send-off, so to speak, before I graduate to other problems.
