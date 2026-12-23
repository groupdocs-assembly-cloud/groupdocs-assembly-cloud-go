# GroupDocs.Assembly Cloud Go SDK

This repository contains GroupDocs.Assembly Cloud SDK for Go source code. This SDK has been developed to help you get started with using our document assembly REST API: build reports and documents from Microsoft Office, OpenDocument, email and text templates using XML or JSON data, and save them as PDF, HTML, images and many other formats.

## Installation

The package is available at [github.com](https://github.com/groupdocs-assembly-cloud/groupdocs-assembly-cloud-go). You can install it with:

```shell
go get github.com/groupdocs-assembly-cloud/groupdocs-assembly-cloud-go@v1.26.12
```

or add the dependency to your go.mod and run `go mod tidy`:

```go
require (
    github.com/groupdocs-assembly-cloud/groupdocs-assembly-cloud-go v1.26.12
)
```

### Create an account
Creating an account is very simple. Go to Dashboard to create a free account.
We’re using Single Sign On across our websites, therefore, if you already have an account with our services, you can use it to also access the [Dashboard](https://dashboard.groupdocs.cloud).

### Create an API client app
Before you can make any requests to GroupDocs Cloud API you need to get a Client Id and a Client Secret. This will be used to invoke GroupDocs Cloud API. You can get it by creating a new [Application](https://dashboard.groupdocs.cloud/applications).

## Assemble document

The template and the data are sent in the request, nothing is read from or written to storage.

```go
package main

import (
    "context"
    "fmt"
    "os"

    assembly "github.com/groupdocs-assembly-cloud/groupdocs-assembly-cloud-go"
    "github.com/antihax/optional"
    "golang.org/x/oauth2/clientcredentials"
)

func main() {
    // Authenticate with the client credentials of your application, the token is requested and refreshed automatically
    conf := clientcredentials.Config{
        ClientID:     "XXXX-XXXX-XXXX-XXXX", // Your Client Id
        ClientSecret: "XXXXXXXXXXXXXXXX",    // Your Client Secret
        TokenURL:     "https://api.groupdocs.cloud/connect/token",
    }
    ctx := context.WithValue(context.Background(), assembly.ContextOAuth2, conf.TokenSource(context.Background()))

    client := assembly.NewAPIClient(assembly.NewConfiguration())

    // The extension of the template file name tells the template format
    template, err := os.Open("template.docx")
    if err != nil {
        fmt.Printf("Failed to open template: %v\n", err)
        return
    }
    data, err := os.ReadFile("data.json")
    if err != nil {
        fmt.Printf("Failed to read data: %v\n", err)
        return
    }

    // The assembled document is returned as a temporary file
    result, _, err := client.AssembleApi.AssembleDocumentDirect(ctx, "pdf", template, string(data),
        &assembly.AssembleApiAssembleDocumentDirectOpts{Culture: optional.NewString("en-US")})
    if err != nil {
        fmt.Printf("Assemble failed: %v\n", err)
        return
    }
    defer os.Remove(result.Name())
    defer result.Close()

    info, _ := result.Stat()
    fmt.Printf("Document assembled successfully: %d bytes\n", info.Size())
}
```

## Assemble document using cloud storage

```go
package main

import (
    "context"
    "fmt"
    "os"

    assembly "github.com/groupdocs-assembly-cloud/groupdocs-assembly-cloud-go"
    "github.com/groupdocs-assembly-cloud/groupdocs-assembly-cloud-go/models"
    "golang.org/x/oauth2/clientcredentials"
)

func main() {
    conf := clientcredentials.Config{
        ClientID:     "XXXX-XXXX-XXXX-XXXX", // Your Client Id
        ClientSecret: "XXXXXXXXXXXXXXXX",    // Your Client Secret
        TokenURL:     "https://api.groupdocs.cloud/connect/token",
    }
    ctx := context.WithValue(context.Background(), assembly.ContextOAuth2, conf.TokenSource(context.Background()))

    client := assembly.NewAPIClient(assembly.NewConfiguration())

    // Upload the template to the cloud storage
    template, err := os.Open("template.docx")
    if err != nil {
        fmt.Printf("Failed to open template: %v\n", err)
        return
    }
    if _, _, err = client.FileApi.UploadFile(ctx, "templates/template.docx", template, nil); err != nil {
        fmt.Printf("Failed to upload template: %v\n", err)
        return
    }

    data, err := os.ReadFile("data.json")
    if err != nil {
        fmt.Printf("Failed to read data: %v\n", err)
        return
    }

    // With OutputPath the document is saved to the storage and the result describes the saved file in JSON.
    // Without OutputPath the result is the document itself.
    options := models.AssembleOptions{
        TemplateFileInfo: &models.TemplateFileInfo{FilePath: "templates/template.docx"},
        SaveFormat:       "pdf",
        ReportData:       string(data),
        OutputPath:       "reports/report.pdf",
    }
    result, _, err := client.AssembleApi.AssembleDocument(ctx, options)
    if err != nil {
        fmt.Printf("Assemble failed: %v\n", err)
        return
    }
    defer os.Remove(result.Name())
    defer result.Close()

    // Download the assembled document
    report, _, err := client.FileApi.DownloadFile(ctx, "reports/report.pdf", nil)
    if err != nil {
        fmt.Printf("Failed to download file: %v\n", err)
        return
    }
    defer os.Remove(report.Name())
    defer report.Close()

    info, _ := report.Stat()
    fmt.Printf("Downloaded %d bytes\n", info.Size())
}
```

## Error handling

When the service returns an error, the error message contains its description, and the error is an
`assembly.GenericSwaggerError` that provides the response body and the `models.ApiErrorResponse` model:

```go
_, _, err := client.AssembleApi.AssembleDocument(ctx, options)
var apiErr assembly.GenericSwaggerError
if errors.As(err, &apiErr) {
    if model, ok := apiErr.Model().(models.ApiErrorResponse); ok {
        fmt.Println(model.Error_.Code, model.Error_.Message)
    }
}
```

## Upgrading from version 21.1 and earlier

Version 26.12 has the same structure as the other GroupDocs Cloud SDKs for Go, which changes the public interface:

| Before | Now |
| --- | --- |
| `import ".../groupdocs-assembly-cloud-go/api"` | `import assembly ".../groupdocs-assembly-cloud-go"` and `".../groupdocs-assembly-cloud-go/models"` |
| `api.NewConfiguration("config.json")`, `client.NewContextWithToken(nil)` | `assembly.NewConfiguration()` and an OAuth 2.0 context made with `golang.org/x/oauth2/clientcredentials` (see the examples above) |
| `client.AssemblyApi` | `client.AssembleApi`, `client.InfoApi`, `client.FileApi`, `client.FolderApi`, `client.StorageApi` |
| `api.FileFormatsResponse`, `api.FormatCollection` | `models.FormatsResult` |
| `Configuration.BaseUrl`, `https://api.groupdocs.cloud` by default, requests did not contain the API version | `Configuration.BasePath`, `https://api.groupdocs.cloud/v1.0` by default |
| Versions `v2006.0.0`, `v2101.0.0` (not valid Go module versions) | `v1.26.12` |

## Running tests

Unit tests do not require a cloud connection. Integration tests in the `test` folder call the API and run when
`TEST_APP_SID` and `TEST_APP_KEY` environment variables contain your Client Id and Client Secret
(`TEST_API_BASE_URL` sets the API URL, `https://api.groupdocs.cloud` by default):

```shell
TEST_APP_SID=XXXX-XXXX-XXXX-XXXX TEST_APP_KEY=XXXXXXXXXXXXXXXX go test ./...
```

## Licensing

GroupDocs.Assembly Cloud Go SDK licensed under [MIT License](LICENSE).

## Resources

+ [**Website**](https://www.groupdocs.cloud)
+ [**Product Home**](https://products.groupdocs.cloud/assembly)
+ [**Documentation**](https://docs.groupdocs.cloud/assembly)
+ [**Free Support Forum**](https://forum.groupdocs.cloud/c/assembly)
+ [**Blog**](https://blog.groupdocs.cloud/categories/groupdocs.assembly-cloud-product-family/)

## Contact Us

Your feedback is very important to us. Please feel free to contact us using our [Support Forums](https://forum.groupdocs.cloud/c/assembly).
