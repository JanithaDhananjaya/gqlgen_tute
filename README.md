# Job Listings GraphQL API (Go + MongoDB)

A simple GraphQL API built with **Go**, **gqlgen**, and **MongoDB Atlas** to manage job listings.  
This project demonstrates GraphQL schema-driven development with full CRUD operations.

---

## 📌 Features
- GraphQL schema-first development with `gqlgen`
- MongoDB Atlas integration
- CRUD operations for job listings
- Environment-based configuration (`.env` file)
- Clean project structure with resolvers and database layer

---

## 🗂️ GraphQL Schema

```graphql
type JobListing {
    id: ID!
    title: String!
    description: String!
    company: String!
    url: String!
}

type Query {
    jobs: [JobListing!]!
    job(id: ID!): JobListing!
}

type Mutation {
    createJobListing(input: CreateJobListingInput!): JobListing!
    updateJobListing(id: ID!, input: UpdateJobListing!): JobListing!
    deleteJobListing(id: ID!): DeleteJobResponse!
}

input CreateJobListingInput {
    title: String!
    description: String!
    company: String!
    url: String!
}

input UpdateJobListing {
    title: String
    description: String
    url: String
}

type DeleteJobResponse {
    deleteJobId: String!
}


⚙️ Setup
1. Clone the repo
git clone https://github.com/yourusername/joblistings-graphql.git
cd joblistings-graphql

2. Install dependencies
go mod tidy

3. Configure environment

Create a .env file in the project root:

MONGODB_URL=mongodb+srv://<username>:<password>@<cluster>.mongodb.net/?retryWrites=true&w=majority
MONGO_DB=tute


⚠️ Make sure .env is ignored by Git (.gitignore).

4. Run the server
go run main.go

🔍 Example Queries
Get all jobs
query {
  jobs {
    id
    title
    company
    url
  }
}

Get a job by ID
query {
  job(id: "64c832cc10e464899781aa50") {
    id
    title
    description
    company
    url
  }
}

Create a job
mutation {
  createJobListing(input: {
    title: "Backend Engineer",
    description: "Go + GraphQL API development",
    company: "Acme Corp",
    url: "https://acme.com/careers"
  }) {
    id
    title
  }
}

Update a job
mutation {
  updateJobListing(id: "64c832cc10e464899781aa50", input: {
    title: "Senior Backend Engineer"
  }) {
    id
    title
  }
}

Delete a job
mutation {
  deleteJobListing(id: "64c832cc10e464899781aa50") {
    deleteJobId
  }
}

📦 Tech Stack

Go
 — Backend language

gqlgen
 — GraphQL server code generation

MongoDB Atlas
 — Cloud database

godotenv
 — Load environment variables in development

🚀 Next Steps

Add authentication (e.g., JWT-based)

Add pagination & filtering to jobs query

Add Dockerfile for containerized deployment

CI/CD pipeline integration

📄 License

MIT License. Feel free to use and adapt.


---

👉 This README gives anyone cloning your repo a clear idea of:
- What the project does  
- How to run it locally  
- Example GraphQL queries  

Would you like me to also add a **section with folder structure** (so new devs know where `databa
