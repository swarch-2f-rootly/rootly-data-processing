# rootly-data-management-backend
Backend repository for rootly - created and managed with terraform

# Tech stack:

- Influx DB: it is optimized for timestamp series
- Go: it is fast and realiable, that is exactly what we need.

# Concerns:

- How we will manage the connections, do we have to use a design pattern like singleton or do we have a new connection each tiem
- Which design patterns are we going to use
- We have to use a layered architecture
- We have to implment clean code and clean architecture practice
- How we will use go routines to optimize the queries
- We have to use hexagonal architecture.
