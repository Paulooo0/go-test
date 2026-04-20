# Go microsservice sample structure:

```
cmd
│  ├─ server
│  │  ├─ main.go
internal
├─ config # environment variables
├─ domain
│  ├─ constant
│  │  ├─ sampleconstant.go
│  ├─ entity
│  │  ├─ sampleentity.go
├─ infra # message queue, aws, etc
├─ repo
│  ├─ samplerepo.go
├─ server
│  ├─ handler
│  ├─ model
│  ├─ route
│  ├─ server.go
│  service
│  ├─ sampleservice
│  │  ├─ sampleservice.go
```

# Repository rules:

1. A layer cannot calls directly a method of the same layer e.g.: service X cannot calls service Y directly
2. Services and Repos uses interface in constructor, handlers just struct
3. Services uses entities, and handlers uses models and parse it to entity 
4. File nomenclature must be lower case. e.g.: sampleservice or samplerepo
5. Services must be in its own package. e.g.: sampleservice is on package sampleservice
6. Avoid do unecessary things and overengineering
7. Always use the best code practices