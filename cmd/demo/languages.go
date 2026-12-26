package main

import (
	"context"

	"github.com/Olian04/webui/pkg/lang"
	"github.com/Olian04/webui/pkg/webui"
)

// Sample is one text, shown in the editor of its language.
type Sample struct{ Text string }

// sampleEditor is a viewer of a text in a language: the editor highlights it with the grammar of the language and
// gives it no language service.
func sampleEditor(title string, l lang.Language, text string) webui.Editor[Sample] {
	return webui.Editor[Sample]{
		Title: title,
		Load:  func(context.Context) (Sample, webui.Loaded) { return Sample{Text: text}, webui.Ready() },
		Content: webui.Code[Sample]{
			Label:    title,
			Load:     func(s Sample) string { return s.Text },
			Language: l,
		},
	}
}

// Languages shows the languages that the code editor highlights with a grammar of webui's own (Monaco has none for
// them), and one that it highlights as a relative (Terraform, as HCL), each with the syntax that is the hardest to get right.
var Languages = webui.Page[webui.None]{
	Path: "/languages",
	View: webui.Stack{
		sampleEditor("TOML", lang.TOML, sampleTOML),
		sampleEditor("Diff", lang.Diff, sampleDiff),
		sampleEditor("Makefile", lang.Makefile, sampleMakefile),
		sampleEditor("Nginx", lang.Nginx, sampleNginx),
		sampleEditor("HTTP", lang.HTTP, sampleHTTP),
		sampleEditor("TeX", lang.TeX, sampleTeX),
		sampleEditor("Haskell", lang.Haskell, sampleHaskell),
		sampleEditor("Terraform, highlighted as HCL", lang.Terraform, sampleTerraform),
	},
}

const sampleTOML = `# A collector
title = "collector"
enabled = true

[server]
listen = ":8080"
timeout = 2.5
started = 2026-01-02T03:04:05Z

[[sinks]]
kind = "file"
path = 'C:\logs\out'
banner = """
two lines
with \u00e9 inside"""
`

const sampleDiff = `diff --git a/main.go b/main.go
index 83db48f..bf2a3c1 100644
--- a/main.go
+++ b/main.go
@@ -1,5 +1,5 @@ func main() {
 package main
-import "fmt"
+import "log"
 func main() {
-	fmt.Println("hi")
+	log.Println("hi")
 }
`

const sampleMakefile = `CC := gcc
CFLAGS ?= -O2 -Wall

.PHONY: all clean

all: app

app: main.o util.o
	$(CC) $(CFLAGS) -o $@ $^

%.o: %.c
	@echo "building $<"
	$(CC) -c $< -o $@

ifeq ($(DEBUG),1)
CFLAGS += -g
endif

clean:
	rm -f *.o app $(wildcard *.tmp)
`

const sampleNginx = `# the front door
worker_processes auto;

events { worker_connections 1024; }

http {
    client_max_body_size 10m;

    server {
        listen 443 ssl;
        server_name example.com;

        location ~* \.(png|jpg)$ {
            expires 30d;
            add_header X-Cache "$upstream_cache_status";
        }

        location / {
            proxy_pass http://app:8080;
            proxy_set_header Host $host;
        }
    }
}
`

const sampleHTTP = `POST /api/devices?limit=10 HTTP/1.1
Host: example.com
Content-Type: application/json

{"name": "sensor-7"}

###

HTTP/1.1 201 Created
Content-Type: application/json
Location: /api/devices/7

{"id": 7}
`

const sampleTeX = `% a short paper
\documentclass{article}
\usepackage{amsmath}

\begin{document}
\section{Results}
We show that $e^{i\pi} + 1 = 0$, and, for $n \ge 1$,
\begin{equation}
  \sum_{k=1}^{n} k = \frac{n(n+1)}{2}.
\end{equation}
Costs rose 5\% over the year.
\end{document}
`

const sampleHaskell = `{-# LANGUAGE LambdaCase #-}
module Main (main) where

import qualified Data.Map as Map

{- A block comment,
   {- and a nested one -} -}

-- | The sum of a list.
total :: [Int] -> Int
total = foldr (+) 0

data Shape = Circle Double | Square Double deriving (Show, Eq)

area :: Shape -> Double
area = \case
  Circle r -> pi * r ^ 2
  Square s -> s * s

main :: IO ()
main = putStrLn "total: " >> print (total [1, 2, 3])
`

const sampleTerraform = `# the bucket
variable "region" {
  type    = string
  default = "eu-west-1"
}

resource "aws_s3_bucket" "logs" {
  bucket = "logs-${var.region}"
  tags   = { team = "platform", count = 3 }
}
`
