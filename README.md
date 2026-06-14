# Carla

## Usage
The system is split up in backend and frontend, with both of them being dockerized, and can be started along with a database with docker compose.
```
docker compose up
```
Then you should be able to access the frontend on http://localhost:8080

To stop the system use: 
```
docker compose down
```

The filtering is whitespace-separated, so you can use it to search for i.e. "White volvo" or similar, even though that information is in different columns in the db.
With each search you get some aggregated data, and also a list of all vehicles matching that filter.


## Data
With the data that I was given, I loaded it into the database. It seemed to be quite clear, and I did not have to do that many assumptions about it.
One place where i made one assumptions was with the line-graph, that is only shows orders with status "completed".


# AI tools
I used Claude Code for this task, but I tried to keep it to mostly for "grunt work" and not for decisions or structure.


## Backend
I've split the data-flow into three "layers". The handler (http), service and repository, with only an interface between them.
This is of separation of concern, and also to make it easier to test and maintain.
In this example, the service layer does nothing, since all calculations are done in the DB, but the idea is that the service should contain all the business logic.
I choose only to implement the API with http, and not graphql, since that is what I am familiar with. But one other idea with these layers is that its easy yo implement other protocols that uses the same db structure and logic, and just put a new handler besides the http one.


## Frontend
I am more of a backend developer, so I tried to keep this as simple as possible, most of it is done with AI.
I choose Vue instead of React because that is what I am familiar with. I haven't gotten the change to learn React yet.


## With more time
I believe that the contracts would change quite a lot if i had some use-cases to work with. As it is right now, i dont know what my "users" are after or how they what to use the api.
Of course the UI is very crude, and could be improved a lot, but I think that is out of scope for this task.
