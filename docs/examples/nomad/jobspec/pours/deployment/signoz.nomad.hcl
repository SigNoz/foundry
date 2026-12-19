job "signoz" {
  type = "service"
  datacenters = ["*"]
  group "signoz" {
    count = 1
    shutdown_delay = "5s"
    network {
      mode = "bridge"
      port "ui" { static = 8080 }
      port "grpc" { static = 4317 }
      port "http" { static = 4318 }
    }

    service {
      name = "signoz"
      provider = "nomad"
      port = "ui"
      check {
        name = "api"
        type = "http"
        path = "/api/v1/health"
        interval = "30s"
        timeout = "5s"
      }
    }
    volume "keeper" {
      type = "host"
      source = "signoz-keeper"
    }
    volume "clickhouse" {
      type = "host"
      source = "signoz-clickhouse"
    }
    volume "metastore" {
      type = "host"
      source = "signoz-metastore"
    }

    task "keeper" {
      driver = "docker"
      config {
        image = "clickhouse/clickhouse-keeper:25.12.5"
        entrypoint = ["/usr/bin/clickhouse-keeper"]
        args = ["--config-file=/local/keeper.yaml"]
      }
      template {
        destination = "local/keeper.yaml"
        data        = "{{ \"bGlzdGVuX2hvc3Q6IDAuMC4wLjAKbG9nZ2VyOgogIGxldmVsOiBpbmZvcm1hdGlvbgogIGNvbnNvbGU6IHRydWUKa2VlcGVyX3NlcnZlcjoKICBmb3VyX2xldHRlcl93b3JkX3doaXRlX2xpc3Q6ICIqIgogIGNvb3JkaW5hdGlvbl9zZXR0aW5nczoKICAgIG9wZXJhdGlvbl90aW1lb3V0X21zOiAxMDAwMAogICAgcmFmdF9sb2dzX2xldmVsOiB3YXJuaW5nCiAgICBzZXNzaW9uX3RpbWVvdXRfbXM6IDMwMDAwCiAgICBmb3JjZV9zeW5jOiBmYWxzZQogICAgc25hcHNob3RfZGlzdGFuY2U6IDEwMDAwMAogICAgc25hcHNob3RzX3RvX2tlZXA6IDMKICBsb2dfc3RvcmFnZV9wYXRoOiAvdmFyL2xpYi9jbGlja2hvdXNlLWtlZXBlci9jb29yZGluYXRpb24vbG9nCiAgcmFmdF9jb25maWd1cmF0aW9uOgogICAgc2VydmVyOgogICAgLSBob3N0bmFtZTogMTI3LjAuMC4xCiAgICAgIHBvcnQ6IDkyMzQKICAgICAgaWQ6IDAKICBzZXJ2ZXJfaWQ6IDAKICBzbmFwc2hvdF9zdG9yYWdlX3BhdGg6IC92YXIvbGliL2NsaWNraG91c2Uta2VlcGVyL2Nvb3JkaW5hdGlvbi9zbmFwc2hvdHMKICB0Y3BfcG9ydDogOTE4MQo=\" | base64Decode }}"
      }
      env = {
      }
      volume_mount {
        volume = "keeper"
        destination = "/var/lib/clickhouse-keeper"
      }
      resources {
        cpu = 250
        memory = 512
      }
    }

    task "histogram-quantile" {
      driver = "docker"
      lifecycle { hook = "prestart" }
      volume_mount {
        volume = "clickhouse"
        destination = "/var/lib/clickhouse"
      }
      config {
        image = "clickhouse/clickhouse-server:25.12.5"
        command = "/bin/sh"
        args = ["-ec", <<-SCRIPT
          case "$(uname -m)" in
            x86_64) arch=amd64 ;;
            aarch64) arch=arm64 ;;
            *) exit 1 ;;
          esac
          mkdir -p /var/lib/clickhouse/user_scripts
          cd /var/lib/clickhouse/user_scripts
          wget -O /tmp/histogram.tar.gz "https://github.com/SigNoz/signoz/releases/download/histogram-quantile%2Fv0.0.1/histogram-quantile_linux_$arch.tar.gz"
          tar -xzf /tmp/histogram.tar.gz
          mv histogram-quantile histogramQuantile
        SCRIPT
        ]
      }
    }

    task "clickhouse" {
      driver = "docker"
      config {
        image = "clickhouse/clickhouse-server:25.12.5"
      }
      template {
        destination = "local/config.yaml"
        data        = "{{ \"cGF0aDogL3Zhci9saWIvY2xpY2tob3VzZS8KdG1wX3BhdGg6IC92YXIvbGliL2NsaWNraG91c2UvdG1wLwp1c2VyX2ZpbGVzX3BhdGg6IC92YXIvbGliL2NsaWNraG91c2UvdXNlcl9maWxlcy8KZm9ybWF0X3NjaGVtYV9wYXRoOiAvdmFyL2xpYi9jbGlja2hvdXNlL2Zvcm1hdF9zY2hlbWFzLwpkaWN0aW9uYXJpZXNfY29uZmlnOiAnKl9kaWN0aW9uYXJ5LnhtbCcKZGlzcGxheV9uYW1lOiBjbHVzdGVyCmRpc3RyaWJ1dGVkX2RkbDoKICAgIHBhdGg6IC9jbGlja2hvdXNlL3Rhc2tfcXVldWUvZGRsCmh0dHBfcG9ydDogODEyMwppbnRlcnNlcnZlcl9odHRwX3BvcnQ6IDkwMDkKbGlzdGVuX2hvc3Q6IDAuMC4wLjAKbG9nZ2VyOgogICAgY29uc29sZTogMQogICAgY291bnQ6IDEwCiAgICBmb3JtYXR0aW5nOgogICAgICAgIHR5cGU6IGNvbnNvbGUKICAgIGxldmVsOiBpbmZvcm1hdGlvbgogICAgc2l6ZTogMTAwME0KbWFjcm9zOgogICAgcmVwbGljYTogIjAwIgogICAgc2hhcmQ6ICIwMCIKcHJvZmlsZXM6CiAgICBkZWZhdWx0OgogICAgICAgIGxvYWRfYmFsYW5jaW5nOiByYW5kb20KICAgICAgICBsb2dfcXVlcmllczogMQpxdW90YXM6CiAgICBkZWZhdWx0OgogICAgICAgIGludGVydmFsOgogICAgICAgICAgICBkdXJhdGlvbjogMzYwMAogICAgICAgICAgICBlcnJvcnM6IDAKICAgICAgICAgICAgZXhlY3V0aW9uX3RpbWU6IDAKICAgICAgICAgICAgcXVlcmllczogMAogICAgICAgICAgICByZWFkX3Jvd3M6IDAKICAgICAgICAgICAgcmVzdWx0X3Jvd3M6IDAKdXNlcl9kaXJlY3RvcmllczoKICB1c2Vyc194bWw6CiAgICBwYXRoOiBjb25maWctMC0wLnlhbWwKcmVtb3RlX3NlcnZlcnM6CiAgY2x1c3RlcjoKICAgIHNoYXJkOgogICAgLSByZXBsaWNhOgogICAgICAgICAgLSBob3N0OiAxMjcuMC4wLjEKICAgICAgICAgICAgcG9ydDogOTAwMAp6b29rZWVwZXI6CiAgbm9kZToKICAgIC0gaG9zdDogMTI3LjAuMC4xCiAgICAgIHBvcnQ6IDkxODEKcXVlcnlfbG9nOgogICAgZmx1c2hfaW50ZXJ2YWxfbWlsbGlzZWNvbmRzOiAzMDAwMAogICAgcGFydGl0aW9uX2J5OiB0b1lZWVlNTShldmVudF9kYXRlKQogICAgdHRsOiAiZXZlbnRfZGF0ZSArIElOVEVSVkFMIDEgREFZIERFTEVURSIKcXVlcnlfdGhyZWFkX2xvZzoKICAgIHR0bDogImV2ZW50X2RhdGUgKyBJTlRFUlZBTCAxIERBWSBERUxFVEUiCnF1ZXJ5X21ldHJpY19sb2c6CiAgICB0dGw6ICJldmVudF9kYXRlICsgSU5URVJWQUwgMSBEQVkgREVMRVRFIgpxdWVyeV92aWV3c19sb2c6CiAgICB0dGw6ICJldmVudF9kYXRlICsgSU5URVJWQUwgMSBEQVkgREVMRVRFIgpwYXJ0X2xvZzoKICAgIHR0bDogImV2ZW50X2RhdGUgKyBJTlRFUlZBTCAxIERBWSBERUxFVEUiCm1ldHJpY19sb2c6CiAgICBmbHVzaF9pbnRlcnZhbF9taWxsaXNlY29uZHM6IDMwMDAwCiAgICB0dGw6ICJldmVudF9kYXRlICsgSU5URVJWQUwgMSBEQVkgREVMRVRFIgphc3luY2hyb25vdXNfbWV0cmljX2xvZzoKICAgIHR0bDogImV2ZW50X2RhdGUgKyBJTlRFUlZBTCAxIERBWSBERUxFVEUiCnRyYWNlX2xvZzoKICAgIGZsdXNoX2ludGVydmFsX21pbGxpc2Vjb25kczogMzAwMDAKICAgIHR0bDogImV2ZW50X2RhdGUgKyBJTlRFUlZBTCAxIERBWSBERUxFVEUiCmVycm9yX2xvZzoKICAgIHR0bDogImV2ZW50X2RhdGUgKyBJTlRFUlZBTCAxIERBWSBERUxFVEUiCmxhdGVuY3lfbG9nOgogICAgdHRsOiAiZXZlbnRfZGF0ZSArIElOVEVSVkFMIDEgREFZIERFTEVURSIKcHJvY2Vzc29yc19wcm9maWxlX2xvZzoKICAgIGZsdXNoX2ludGVydmFsX21pbGxpc2Vjb25kczogMzAwMDAKICAgIHR0bDogImV2ZW50X2RhdGUgKyBJTlRFUlZBTCAxIERBWSBERUxFVEUiCnNlc3Npb25fbG9nOgogICAgdHRsOiAiZXZlbnRfZGF0ZSArIElOVEVSVkFMIDEgREFZIERFTEVURSIKdGV4dF9sb2c6CiAgICBmbHVzaF9pbnRlcnZhbF9taWxsaXNlY29uZHM6IDMwMDAwCiAgICB0dGw6ICJldmVudF9kYXRlICsgSU5URVJWQUwgMSBEQVkgREVMRVRFIgp6b29rZWVwZXJfbG9nOgogICAgdHRsOiAiZXZlbnRfZGF0ZSArIElOVEVSVkFMIDEgREFZIERFTEVURSIKdGNwX3BvcnQ6IDkwMDAKdXNlcl9kZWZpbmVkX2V4ZWN1dGFibGVfZnVuY3Rpb25zX2NvbmZpZzogJypmdW5jdGlvbnMueWFtbCcKdXNlcl9zY3JpcHRzX3BhdGg6IC92YXIvbGliL2NsaWNraG91c2UvdXNlcl9zY3JpcHRzLwp1c2VyczoKICAgIGRlZmF1bHQ6CiAgICAgICAgYWNjZXNzX21hbmFnZW1lbnQ6IDEKICAgICAgICBuYW1lZF9jb2xsZWN0aW9uX2NvbnRyb2w6IDEKICAgICAgICBuZXR3b3JrczoKICAgICAgICAgICAgaXA6IDo6LzAKICAgICAgICBwYXNzd29yZDogIiIKICAgICAgICBwcm9maWxlOiBkZWZhdWx0CiAgICAgICAgcXVvdGE6IGRlZmF1bHQKICAgICAgICBzaG93X25hbWVkX2NvbGxlY3Rpb246IDEKICAgICAgICBzaG93X25hbWVkX2NvbGxlY3Rpb25fc2VjcmV0czogMQo=\" | base64Decode }}"
      }
      template {
        destination = "local/functions.yaml"
        data        = "{{ \"ZnVuY3Rpb25zOgogIGFyZ3VtZW50OgogICAgICAtIG5hbWU6IGJ1Y2tldHMKICAgICAgICB0eXBlOiBBcnJheShGbG9hdDY0KQogICAgICAtIG5hbWU6IGNvdW50cwogICAgICAgIHR5cGU6IEFycmF5KEZsb2F0NjQpCiAgICAgIC0gbmFtZTogcXVhbnRpbGUKICAgICAgICB0eXBlOiBGbG9hdDY0CiAgY29tbWFuZDogLi9oaXN0b2dyYW1RdWFudGlsZQogIGZvcm1hdDogQ1NWCiAgbmFtZTogaGlzdG9ncmFtUXVhbnRpbGUKICByZXR1cm5fdHlwZTogRmxvYXQ2NAogIHR5cGU6IGV4ZWN1dGFibGUK\" | base64Decode }}"
      }
      env = {
        "CLICKHOUSE_CONFIG" = "/local/config.yaml"
        "CLICKHOUSE_SKIP_USER_SETUP" = "1"
      }
      volume_mount {
        volume = "clickhouse"
        destination = "/var/lib/clickhouse"
      }
      resources {
        cpu = 1500
        memory = 4096
      }
    }
    task "postgres" {
      driver = "docker"
      config { image = "postgres:16" }
      env = {
        "POSTGRES_DB" = "signoz"
        "POSTGRES_PASSWORD" = "signoz"
        "POSTGRES_USER" = "signoz"
      }
      volume_mount {
        volume = "metastore"
        destination = "/var/lib/postgresql/data"
      }
      resources {
        cpu = 250
        memory = 512
      }
    }

    task "signoz" {
      driver = "docker"
      config { image = "signoz/signoz:latest" }
      env = {
        "SIGNOZ_SQLSTORE_POSTGRES_DSN" = "postgres://signoz:signoz@127.0.0.1:5432/signoz?sslmode=disable"
        "SIGNOZ_SQLSTORE_PROVIDER" = "postgres"
        "SIGNOZ_TELEMETRYSTORE_CLICKHOUSE_DSN" = "tcp://127.0.0.1:9000"
        "SIGNOZ_TELEMETRYSTORE_PROVIDER" = "clickhouse"
      }
      resources {
        cpu = 500
        memory = 1024
      }
    }

    task "ingester" {
      driver = "docker"
      config {
        image = "signoz/signoz-otel-collector:latest"
        entrypoint = ["/bin/sh"]
        args = ["-ec", <<-SCRIPT
          /signoz-otel-collector migrate ready
          /signoz-otel-collector migrate bootstrap
          /signoz-otel-collector migrate sync up
          /signoz-otel-collector migrate async up
          exec /signoz-otel-collector --config=/local/ingester.yaml --manager-config=/local/opamp.yaml --copy-path=/var/tmp/collector-config.yaml
        SCRIPT
        ]
      }
      env = {
        "SIGNOZ_OTEL_COLLECTOR_CLICKHOUSE_DSN" = "tcp://127.0.0.1:9000"
        "SIGNOZ_OTEL_COLLECTOR_TIMEOUT" = "10m"
      }
      template {
        destination = "local/ingester.yaml"
        data        = "{{ \"Y29ubmVjdG9yczoKICBzaWdub3ptZXRlcjoKICAgIG1ldHJpY3NfZmx1c2hfaW50ZXJ2YWw6IDFoCiAgICBkaW1lbnNpb25zOgogICAgICAtIG5hbWU6IHNlcnZpY2UubmFtZQogICAgICAtIG5hbWU6IGRlcGxveW1lbnQuZW52aXJvbm1lbnQKICAgICAgLSBuYW1lOiBob3N0Lm5hbWUKcmVjZWl2ZXJzOgogIG90bHA6CiAgICBwcm90b2NvbHM6CiAgICAgIGdycGM6CiAgICAgICAgZW5kcG9pbnQ6ICIwLjAuMC4wOjQzMTciCiAgICAgIGh0dHA6CiAgICAgICAgZW5kcG9pbnQ6ICIwLjAuMC4wOjQzMTgiCnByb2Nlc3NvcnM6CiAgYmF0Y2g6CiAgICBzZW5kX2JhdGNoX3NpemU6IDUwMDAwCiAgICBzZW5kX2JhdGNoX21heF9zaXplOiA1NTAwMAogICAgdGltZW91dDogNXMKICBiYXRjaC9tZXRlcjoKICAgIHNlbmRfYmF0Y2hfc2l6ZTogMjAwMDAKICAgIHNlbmRfYmF0Y2hfbWF4X3NpemU6IDI1MDAwCiAgICB0aW1lb3V0OiA1cwogIHNpZ25venNwYW5tZXRyaWNzL2RlbHRhOgogICAgbWV0cmljc19leHBvcnRlcjogc2lnbm96Y2xpY2tob3VzZW1ldHJpY3MKICAgIG1ldHJpY3NfZmx1c2hfaW50ZXJ2YWw6IDYwcwogICAgbGF0ZW5jeV9oaXN0b2dyYW1fYnVja2V0czoKICAgICAgLSAxMDB1cwogICAgICAtIDFtcwogICAgICAtIDJtcwogICAgICAtIDZtcwogICAgICAtIDEwbXMKICAgICAgLSA1MG1zCiAgICAgIC0gMTAwbXMKICAgICAgLSAyNTBtcwogICAgICAtIDUwMG1zCiAgICAgIC0gMTAwMG1zCiAgICAgIC0gMTQwMG1zCiAgICAgIC0gMjAwMG1zCiAgICAgIC0gNXMKICAgICAgLSAxMHMKICAgICAgLSAyMHMKICAgICAgLSA0MHMKICAgICAgLSA2MHMKICAgIGRpbWVuc2lvbnNfY2FjaGVfc2l6ZTogMTAwMDAwCiAgICBhZ2dyZWdhdGlvbl90ZW1wb3JhbGl0eTogQUdHUkVHQVRJT05fVEVNUE9SQUxJVFlfREVMVEEKICAgIGVuYWJsZV9leHBfaGlzdG9ncmFtOiB0cnVlCiAgICBkaW1lbnNpb25zOgogICAgICAtIG5hbWU6IHNlcnZpY2UubmFtZXNwYWNlCiAgICAgICAgZGVmYXVsdDogZGVmYXVsdAogICAgICAtIG5hbWU6IGRlcGxveW1lbnQuZW52aXJvbm1lbnQKICAgICAgICBkZWZhdWx0OiBkZWZhdWx0CiAgICAgIC0gbmFtZTogc2lnbm96LmNvbGxlY3Rvci5pZAogICAgICAtIG5hbWU6IHNlcnZpY2UudmVyc2lvbgogIHNpZ25venNwYW5tYXBwZXI6CiAgICBncm91cHM6IFtdCiAgc2lnbm96bGxtcHJpY2luZzoKICAgIGF0dHJzOgogICAgICBtb2RlbDogZ2VuX2FpLnJlcXVlc3QubW9kZWwKICAgICAgaW46IGdlbl9haS51c2FnZS5pbnB1dF90b2tlbnMKICAgICAgb3V0OiBnZW5fYWkudXNhZ2Uub3V0cHV0X3Rva2VucwogICAgICBjYWNoZV9yZWFkOiBnZW5fYWkudXNhZ2UuY2FjaGVfcmVhZC5pbnB1dF90b2tlbnMKICAgICAgY2FjaGVfd3JpdGU6IGdlbl9haS51c2FnZS5jYWNoZV9jcmVhdGlvbi5pbnB1dF90b2tlbnMKICAgIGRlZmF1bHRfcHJpY2luZzoKICAgICAgcnVsZXM6IFtdCiAgICBvdXRwdXRfYXR0cnM6CiAgICAgIGluOiBzaWdub3ouZ2VuX2FpLnVzYWdlLmlucHV0X3Rva2Vucy5jb3N0CiAgICAgIG91dDogc2lnbm96Lmdlbl9haS51c2FnZS5vdXRwdXRfdG9rZW5zLmNvc3QKICAgICAgY2FjaGVfcmVhZDogc2lnbm96Lmdlbl9haS51c2FnZS5jYWNoZV9yZWFkLmlucHV0X3Rva2Vucy5jb3N0CiAgICAgIGNhY2hlX3dyaXRlOiBzaWdub3ouZ2VuX2FpLnVzYWdlLmNhY2hlX3dyaXRlLmlucHV0X3Rva2Vucy5jb3N0CiAgICAgIHRvdGFsOiBzaWdub3ouZ2VuX2FpLnVzYWdlLnRva2Vucy5jb3N0CiAgc2lnbm96bG9nc25vcm1hbGl6ZXI6IHt9CiAgZmlsdGVyL2Ryb3Bfc3RhbGU6CiAgICBlcnJvcl9tb2RlOiBpZ25vcmUKICAgIGxvZ3M6CiAgICAgIGxvZ19yZWNvcmQ6CiAgICAgICAgLSB0aW1lX3VuaXhfbmFubyAhPSAwIGFuZCB0aW1lIDwgTm93KCkgLSBEdXJhdGlvbigiMzYwaCIpCiAgICAgICAgLSB0aW1lX3VuaXhfbmFubyA9PSAwIGFuZCBvYnNlcnZlZF90aW1lX3VuaXhfbmFubyAhPSAwIGFuZCBvYnNlcnZlZF90aW1lIDwgTm93KCkgLSBEdXJhdGlvbigiMzYwaCIpCiAgICBtZXRyaWNzOgogICAgICBkYXRhcG9pbnQ6CiAgICAgICAgLSB0aW1lX3VuaXhfbmFubyAhPSAwIGFuZCB0aW1lIDwgTm93KCkgLSBEdXJhdGlvbigiMzYwaCIpCiAgICB0cmFjZXM6CiAgICAgIHNwYW46CiAgICAgICAgLSBzdGFydF90aW1lX3VuaXhfbmFubyAhPSAwIGFuZCBzdGFydF90aW1lIDwgTm93KCkgLSBEdXJhdGlvbigiMzYwaCIpCmV4cG9ydGVyczoKICBjbGlja2hvdXNldHJhY2VzOgogICAgZGF0YXNvdXJjZTogdGNwOi8vMTI3LjAuMC4xOjkwMDAvc2lnbm96X3RyYWNlcwogICAgbG93X2NhcmRpbmFsX2V4Y2VwdGlvbl9ncm91cGluZzogJHtlbnY6TE9XX0NBUkRJTkFMX0VYQ0VQVElPTl9HUk9VUElOR30KICAgIHVzZV9uZXdfc2NoZW1hOiB0cnVlCiAgICB0aW1lb3V0OiA0NXMKICAgIHNlbmRpbmdfcXVldWU6CiAgICAgIGVuYWJsZWQ6IGZhbHNlCiAgc2lnbm96Y2xpY2tob3VzZW1ldHJpY3M6CiAgICBkc246IHRjcDovLzEyNy4wLjAuMTo5MDAwL3NpZ25vel9tZXRyaWNzCiAgICB0aW1lb3V0OiA0NXMKICAgIHNlbmRpbmdfcXVldWU6CiAgICAgIGVuYWJsZWQ6IGZhbHNlCiAgY2xpY2tob3VzZWxvZ3NleHBvcnRlcjoKICAgIGRzbjogdGNwOi8vMTI3LjAuMC4xOjkwMDAvc2lnbm96X2xvZ3MKICAgIHVzZV9uZXdfc2NoZW1hOiB0cnVlCiAgICB0aW1lb3V0OiA0NXMKICAgIHNlbmRpbmdfcXVldWU6CiAgICAgIGVuYWJsZWQ6IGZhbHNlCiAgc2lnbm96Y2xpY2tob3VzZW1ldGVyOgogICAgZHNuOiB0Y3A6Ly8xMjcuMC4wLjE6OTAwMC9zaWdub3pfbWV0ZXIKICAgIHRpbWVvdXQ6IDQ1cwogICAgc2VuZGluZ19xdWV1ZToKICAgICAgZW5hYmxlZDogZmFsc2UKICBtZXRhZGF0YWV4cG9ydGVyOgogICAgZW5hYmxlZDogdHJ1ZQogICAgZHNuOiB0Y3A6Ly8xMjcuMC4wLjE6OTAwMC9zaWdub3pfbWV0YWRhdGEKICAgIHRpbWVvdXQ6IDQ1cwogICAgY2FjaGU6CiAgICAgIHByb3ZpZGVyOiBpbl9tZW1vcnkKZXh0ZW5zaW9uczoKICBzaWdub3pfaGVhbHRoX2NoZWNrOgogICAgZW5kcG9pbnQ6ICIwLjAuMC4wOjEzMTMzIgogIHBwcm9mOgogICAgZW5kcG9pbnQ6ICIwLjAuMC4wOjE3NzciCnNlcnZpY2U6CiAgdGVsZW1ldHJ5OgogICAgbG9nczoKICAgICAgZW5jb2Rpbmc6IGpzb24KICBleHRlbnNpb25zOgogICAgLSBzaWdub3pfaGVhbHRoX2NoZWNrCiAgICAtIHBwcm9mCiAgcGlwZWxpbmVzOgogICAgdHJhY2VzOgogICAgICByZWNlaXZlcnM6CiAgICAgICAgLSBvdGxwCiAgICAgIHByb2Nlc3NvcnM6CiAgICAgICAgLSBzaWdub3pzcGFubWV0cmljcy9kZWx0YQogICAgICAgIC0gc2lnbm96c3Bhbm1hcHBlcgogICAgICAgIC0gc2lnbm96bGxtcHJpY2luZwogICAgICAgIC0gZmlsdGVyL2Ryb3Bfc3RhbGUKICAgICAgICAtIGJhdGNoCiAgICAgIGV4cG9ydGVyczoKICAgICAgICAtIGNsaWNraG91c2V0cmFjZXMKICAgICAgICAtIHNpZ25vem1ldGVyCiAgICAgICAgLSBtZXRhZGF0YWV4cG9ydGVyCiAgICBtZXRyaWNzOgogICAgICByZWNlaXZlcnM6CiAgICAgICAgLSBvdGxwCiAgICAgIHByb2Nlc3NvcnM6CiAgICAgICAgLSBmaWx0ZXIvZHJvcF9zdGFsZQogICAgICAgIC0gYmF0Y2gKICAgICAgZXhwb3J0ZXJzOgogICAgICAgIC0gc2lnbm96Y2xpY2tob3VzZW1ldHJpY3MKICAgICAgICAtIHNpZ25vem1ldGVyCiAgICAgICAgLSBtZXRhZGF0YWV4cG9ydGVyCiAgICBsb2dzOgogICAgICByZWNlaXZlcnM6CiAgICAgICAgLSBvdGxwCiAgICAgIHByb2Nlc3NvcnM6CiAgICAgICAgLSBzaWdub3psb2dzbm9ybWFsaXplcgogICAgICAgIC0gZmlsdGVyL2Ryb3Bfc3RhbGUKICAgICAgICAtIGJhdGNoCiAgICAgIGV4cG9ydGVyczoKICAgICAgICAtIGNsaWNraG91c2Vsb2dzZXhwb3J0ZXIKICAgICAgICAtIHNpZ25vem1ldGVyCiAgICAgICAgLSBtZXRhZGF0YWV4cG9ydGVyCiAgICBtZXRyaWNzL21ldGVyOgogICAgICByZWNlaXZlcnM6CiAgICAgICAgLSBzaWdub3ptZXRlcgogICAgICBwcm9jZXNzb3JzOgogICAgICAgIC0gYmF0Y2gvbWV0ZXIKICAgICAgZXhwb3J0ZXJzOgogICAgICAgIC0gc2lnbm96Y2xpY2tob3VzZW1ldGVyCg==\" | base64Decode }}"
      }
      template {
        destination = "local/opamp.yaml"
        data        = "{{ \"c2VydmVyX2VuZHBvaW50OiB3czovLzEyNy4wLjAuMTo0MzIwL3YxL29wYW1wCg==\" | base64Decode }}"
      }
      resources {
        cpu = 500
        memory = 1024
      }
    }
  }
}
