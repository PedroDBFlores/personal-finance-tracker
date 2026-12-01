Personal Finance Tracker enables the user to have a centralized point where accounts, movements and investment tracking can be done, simplifying the way that net worth is observed, without the use of multiple applications.

## 1.1 Requirements Overview

The goal of Personal Finance Tracker is to track your accounts, movements, investment (and their transactions), so that you can easily track your net worth.

### Basic Requirements

| ID    | Requirement                               | Explanation                                                                                            |
| ----- | ----------------------------------------- | ------------------------------------------------------------------------------------------------------ |
| PFT-1 | Create/modify/delete accounts             | User can create/modify/delete accounts                                                                 |
| PFT-2 | Create/modify/delete movements            | User can create/modify/delete movements                                                                |
| PFT-3 | Create/modify/delete investments          | User can create/modify/delete investments                                                              |
| PFT-4 | Add/modify/delete investment transactions | User can add/modify/delete investment transactions                                                     |
| PFT-5 | Net worth                                 | User can have an overview of it's net worth, as a current value and also the history of the net worth. |
### Required checks


| Check               | Explanation                                                                                |
| ------------------- | ------------------------------------------------------------------------------------------ |
| Non-negative values | No negative values are allowed, use the 'Debit/Loss' type to represent a 'negative' value. |
## 1.2 Quality Goals (from ISO 25010)

| Priority | Quality Goal         | Scenario                                                                   |
| -------- | -------------------- | -------------------------------------------------------------------------- |
| 1        | Integrity            | No loss of precision on the monetary values is tolerated                   |
| 1        | Testability          | Components should be tested, especially in the hot paths                   |
| 1        | Resource Utilization | Software should be lightweight to be self-deployed in a customer's machine |
| 2        | User Assistance      | User interface should be localized to the user's language preference       |
## 1.3 Stakeholders


| Role               | Description          | Goal, Intention                     |
| ------------------ | -------------------- | ----------------------------------- |
| Software Developer | Developer            | Implements the defined architecture |
| User               | Uses the application | Wants to manage their net worth     |


