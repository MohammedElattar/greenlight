# Directory structure
    - bin -> will contain the binary files that will be used when deploying our application
    - cmd/api -> that directory will contain our project source code and api interacting like the http server and authentication and http endpoints
        that the client will interact with

    - migrations -> This contains the sql migrations scripts used to form our database schema
    - internal -> Contains code that can be resued in our application like validations and sending email logic and so on and models
        so we will import files from this internal directory into our cmd/api directory but never the vice versa!

    - remote -> The directory will contain the configurtaion files that will be used when deploying the application
    - go.mod -> will declare our project dependencies and used go version

    - MakeFile -> 

