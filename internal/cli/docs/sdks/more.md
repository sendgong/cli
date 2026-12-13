---
title: "Other languages"
description: "PHP and Laravel SDKs are planned; any HTTP client works today."
sidebar:
  order: 5
---

PHP (with a Laravel package) SDKs are planned. Until then, any HTTP client
works: the API is plain JSON over HTTPS, described by the OpenAPI document at
`https://api.sendgong.com/openapi.json`, from which you can
generate a client. Every SDK passes the same conformance suite, so headers,
retries and errors behave alike across languages.
