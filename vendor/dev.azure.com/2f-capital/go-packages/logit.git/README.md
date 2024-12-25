# logit

## Getting started

### importing the package

1. #### prerequisites
- must have a read access to this repository
2. Setup private repository access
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
   go get dev.azure.com/2f-capital/go-packages/logit.git@latest

### Usage

- hello world example
```go
    zapLogger, _ := zap.NewProduction() // error is ignored for brevity
    logger := logx.New(zapLogger, logx.Options{})
    logger.Info(nil, "hello world!")
```

- adding custom context values
```go
    zapLogger, _ := zap.NewProduction()
    logger := logx.New(zapLogger, logx.Options{
        ExtractFields: []logx.ExtractField{
            {
                KeyInContext: "time-till-explosion",
                Func: func(a any) zap.Field {
                    if v, ok := a.(int); ok {
                        return zap.Int("time-till-explosion", v)
                    }
				
                    return zap.Skip()
                },
            },
        },
    })

    ctx := context.WithValue(context.Background(), "time-till-explosion", 3)
    logger.Info(ctx, "explosion in 3... 2... 1...")
	// sample output
	// {"level":"info","ts":1679648170.448736,"caller":"logx/logx.go:159","msg":"explosion in 3... 2... 1...","time":"2023-03-24T11:56:10+03:00","time-till-explosion":3}
```

***Happy coding!!!***