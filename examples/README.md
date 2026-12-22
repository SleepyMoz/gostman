# Example collections

Each folder here is a Gostman workspace: plain YAML files you can open in the desktop app with **Open folder**, or run from the command line. They call public test APIs, so they work without an account or a key of your own. `spec-first` needs no network at all: it runs against the local mock server.

| Folder | What it shows |
| --- | --- |
| [`todo-api`](todo-api) | Folder headers, two environments, chaining one response into the next request, assertions that compare against variables, a saved example on every request for the mock server, a data file, and a flow that retries, loops over a list and fails with its own message. Calls [JSONPlaceholder](https://jsonplaceholder.typicode.com), or the mock with the `Mock` environment. |
| [`auth-and-secrets`](auth-and-secrets) | Auth set once on a folder and inherited by its requests, a request with its own auth, a request that expects a 401, secrets passed at run time instead of stored in the files, and a post-response script that fails the run when a secret is missing. Calls [httpbin](https://httpbin.org). |
| [`spec-first`](spec-first) | An OpenAPI spec written first: two versions of a small Pets API, requests generated from the first with `gostman import`, and a `Mock` environment that serves the spec. Shows `lint`, `diff`, `mock --openapi` and contract checks with `run --contract --coverage`. Runs without a network. |

## Run them

Install the command line first (see [Getting started](../docs/getting-started.md#install-the-command-line)), then from the root of this repository:

```bash
gostman run examples/todo-api --env Public
gostman run examples/todo-api --env Public --data examples/todo-api/todos.csv --only "Todos/Create a todo"
gostman flow run "Check todos" --workspace examples/todo-api --env Public
gostman mock examples/todo-api --port 4010
gostman run examples/todo-api --env Mock    # in a second terminal, while the mock runs

API_TOKEN=any-token PASSWORD=any-password \
  gostman run examples/auth-and-secrets --env Public --var-from-env API_TOKEN --var-from-env PASSWORD
```

The spec-first example uses the commands for a spec you write yourself:

```bash
# Lint finds the mistakes planted in the spec and exits 1
gostman lint examples/spec-first/specs/pets.yaml

# Diff finds one breaking change and exits 1
gostman diff examples/spec-first/specs/pets.yaml examples/spec-first/specs/pets-v2.yaml --fail-on breaking

# Start the mock from the first spec (leave it running), then run the workspace in a second terminal
gostman mock --openapi examples/spec-first/specs/pets.yaml --port 4012
gostman run examples/spec-first --env Mock --contract examples/spec-first/specs/pets.yaml --coverage
```

What each command shows:

- `lint` reports `1 error, 2 warnings, 1 info` and exits 1. The error is the missing `info.version`. The warnings are the missing `operationId` on `Get one pet` and the missing 4xx or default response on `List all pets`. The info is the missing `info.description`. These four problems are on purpose. Fix the error and the command exits 0, because the other three are not errors.
- `diff` prints `breaking POST /pets requestBody.species: required property added`, two non-breaking changes (the new optional `age` property on `Pet`), and the version change. It exits 1 because of the breaking change.
- `run` passes all three requests and exits 0. With `--contract` each response is also checked against the spec, and the summary prints a Contract line. With `--coverage` the summary prints the coverage: 3 of 3 operations and 3 of 5 documented responses. The 400 on `POST /pets` and the 404 on `GET /pets/{petId}` are listed as not called, because the mock answers every valid request with the success response.

On Windows PowerShell, set the variables first with `$env:API_TOKEN = "any-token"` and `$env:PASSWORD = "any-password"`.

## Open them in the app

1. In the desktop app, choose the storage button in the header, then **Open folder**, and pick `examples/todo-api`.
2. The folder opens restricted because you did not create it. Open the same menu and choose **Trust this folder** to allow its scripts.
3. Pick **Public** in the environment picker and send **List todos**, then **Get one todo**.

The [tutorial](../docs/tutorial-first-collection.md) builds `todo-api` from scratch and explains each part.

## Layout

```
todo-api/
  gostman.yaml              marks the folder as a workspace
  environments/Public.yaml  variables for the Public environment
  environments/Mock.yaml    the same variables, with baseUrl on the mock server
  Todos/folder.yaml         folder settings: headers, auth, variables
  Todos/List todos.yaml     one file per request
  todos.csv                 a data file for gostman run --data
  flows/check-todos.yaml    a flow: list, open the first three, create one

spec-first/
  gostman.yaml              marks the folder as a workspace
  specs/pets.yaml           the API as first written; holds the planted lint mistakes
  specs/pets-v2.yaml        the same API with one breaking and one harmless change
  environments/Mock.yaml    baseUrl on the mock server that serves pets.yaml
  pets-api/folder.yaml      the folder gostman import created, with baseUrl
  pets-api/*.yaml           one request per operation, with checks and a saved example
```

The folder layout is described in [Folders, mock server and capture](../docs/workspaces-and-mock.md).
