## 3.1 Business context

```mermaid
flowchart LR

person@{ shape: person, label: "User"}
subgraph Personal Finance Tracker
ui[User interface]
api[API]
db@{ shape: cyl, label: "Database" }
end

person -- inputs data --> ui
ui <-- HTTP --> api
api <--> db
```

| Neighbor | Description                                        |
| -------- | -------------------------------------------------- |
| User     | Uses the Personal Finance Tracker software locally |
## 3.2 Deployment context

```mermaid
architecture-beta

group pft(cloud)[Personal Finance Tracker]

service frontend(server)[Frontend] in pft
service api(server)[API] in pft
service db(database)[Database] in pft

frontend:R <--> L:api
api:R <--> L:db

```

| Node/Artifact | Description                                                 |
| ------------- | ----------------------------------------------------------- |
| Frontend      | Where the Personal Finance Tracker UI is served to the user |
| API           | The API for the Personal Finance Tracker                    |
| Database      | The database to be used by the Personal Finance Tracker     |
