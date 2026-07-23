# WebArchiver

WebArchiver is a local HTTP/HTTPS proxy and archiving tool designed to record web traffic and serve it offline. It features a minimalist Web UI for switching between operational modes.

## Modes of Operation

1. **Pass-Through**: Acts as a standard proxy without recording traffic.
2. **Record**: Intercepts requests, forwards them to the internet, and records the response metadata (in SQLite) and payload (in local files).
3. **Archive (Offline)**: Intercepts requests and attempts to serve them from the local archive. If the content is not found, a friendly offline page is shown.

## Building from Source

To build WebArchiver from source, you need to have Go 1.25+ installed.

```bash
go build -o WebArchiver.exe ./cmd/webarchiver
```

## Running the Application

Simply run the executable:

```bash
./WebArchiver.exe
```

By default, the Web UI will be available at `http://127.0.0.1:8080`, and the proxy will run on `http://127.0.0.1:8081`. You can configure the ports using flags:

```bash
./WebArchiver.exe --ui-port=9090 --proxy-port=9091
```

## Setup Certificate Authority (CA) on Windows

To intercept HTTPS traffic, WebArchiver generates a local Root CA (`ca.crt` and `ca.key`) on startup. You must install and trust this certificate in your system for the proxy to work without browser warnings.

1. Start WebArchiver.
2. Open the Web UI (`http://127.0.0.1:8080`).
3. Click the **Download Root CA** button to download `ca.crt`.
4. Double-click `ca.crt` in Windows Explorer.
5. Click **Install Certificate...**.
6. Select **Current User** or **Local Machine** and click Next.
7. Choose **Place all certificates in the following store** and click **Browse**.
8. Select **Trusted Root Certification Authorities** and click **OK**.
9. Complete the wizard and accept the security warning if prompted.

Now, configure your browser or system to use `127.0.0.1:8081` (or your configured proxy port) as the HTTP and HTTPS proxy.

## Project Structure

* `cmd/webarchiver/`: The main application entry point.
* `pkg/ca/`: Certificate Authority generation and loading.
* `pkg/proxy/`: The MITM Proxy engine and request handlers.
* `pkg/storage/`: SQLite database and file-based blob storage for archived data.
* `pkg/ui/`: Minimalist local HTTP Web UI.
