# PageWave

## Getting started

### importing the package

1. #### prerequisites
- must have a read access to this repository
2. Setup private repository access 
- using access token
   1. Generate an access token in your azure devops account with only the `Code (read)` scope. 
   2. Setup GOPRIVATE environment variable to consider this repository as private.
      ```shell
      go env -w GOPRIVATE="dev.azure.com"
      ```
   3. update your git configuration in `~/.gitconfig` to include the following configuration
      ```shell
      [url "https://<user>:<token>@dev.azure.com/2f-capital/go-packages/pagewave"]
          insteadOf = https://dev.azure.com/2f-capital/go-packages/pagewave
      ```
- using ssh authentication (recommended)
   1. Setup GOPRIVATE environment variable to consider this repository as private.
       ```shell
       go env -w GOPRIVATE="dev.azure.com"
       ```
   2. Assuming you have already setup your ssh key authentication, add the following configuration to your git configuration in `~/.gitconfig`
      ```shell
      [url "git@ssh.dev.azure.com:v3/2f-capital/"]
          insteadOf = https://dev.azure.com/2f-capital/
  > On a Windows machine, the .gitconfig file is located at your `HOME` environment variable which is usually set to `C:/Users/<User-Name>/`.

  > More information on how to set up go get for private repositories can be found [here](https://learn.microsoft.com/en-us/azure/devops/repos/git/go-get?view=azure-devops)
3. Install the package to your project and start right away. `latest` can be any other version 
   ```shell
   go get dev.azure.com/2f-capital/go-packages/pagewave.git@latest
   ```

### basic usage

In order to generate the filtering SQL, you have to follow the following query model for your frontend client
```go
type PgnFltQueryParams struct {
    // Sort holds an object string of type Sort
    Sort string `json:"sort" form:"sort"`
    // Filter holds an array of object of type Filter
    Filter string `json:"filter" form:"filter"`
    // Search holds a search string
    Search string `json:"search" form:"search"`
    // Page is the page number to return
    Page int `json:"page" form:"page"`
    // PerPage is the number of values per page
    PerPage int `json:"per_page" form:"per_page"`
    // LinkOperator is the operator used to link multiple filters
    LinkOperator string `json:"link_operator" form:"link_operator"`
}
```
After you have successfully unmarshalled your filtering request with the above model,
you can use the `ToFilterParams` method of the model to get the actual filtering model
to be used for parsing your SQL. any validation errors will be returned and you should
handle them appropriately.
```go
fieldTypes := []FieldType{
	{
		Name:"name",
		Type: String,
	},
	{
		Name:"isActive",
		Type: Boolean
	},
	{
		Name:"created_at",
		Type: Time
	}
}

defaults := Defaults{
    Sort: []Sort{
        {
            Field: "created_at",
            Sort:  SortDesc,
        },
    },
    PerPage: 10,
}

filterModel, err := v.Query.ToFilterParams(fieldTypes, defaults)
```
Then you can use the `ComposeFilterSQL` function to convert the model to cockroachdb compatible SQL.
```go
filterSQL := ComposeFilterSQL(filterModel)
```
> the generated sql will include a  `WHERE` clause including all filters and the search query, a `LIMIT` and an `OFFSET` for pagination.
> 
> it will be in the format `WHERE $filters ORDER BY $sorts LIMIT $limit OFFSET $offset`

***Happy coding!!!***