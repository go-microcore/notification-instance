# Microcore Notification Instance

[![Build](https://github.com/go-microcore/notification-instance/actions/workflows/release.yaml/badge.svg)](https://github.com/go-microcore/notification-instance/actions/workflows/release.yaml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Docker Pulls](https://img.shields.io/docker/pulls/microcorelab/notification-instance.svg)](https://hub.docker.com/r/microcorelab/notification-instance)

> **⚠️ Release Candidate — Not Production Ready**
>
> This project is currently in Release Candidate (RC) status and is not yet recommended for production use. The core architecture and public APIs are established, but the project is still undergoing production hardening, including further testing, operational validation, and refinement of edge cases. The current release is intended for evaluation, development, experimentation, and early adoption. Production readiness is planned for a future stable release.

Notification instance is the messaging backbone for the Microcore platform: it manages the creation, scheduling, dispatch, and tracking of email and Telegram communication in a way that is reliable enough to underpin security flows and product operations. It is not just a mailer; it is a delivery platform with templates, folders, audit trails, retries, and searchable history. In a modern platform, notifications are often the difference between a secure flow and a broken user experience, and this service treats them as first-class system infrastructure. It is built for systems that need operational communication, identity verification, and strong delivery accountability — not just ad hoc SMTP calls.

## Features

- Multi-channel delivery
  - Email sending
  - Telegram sending
  - Structured message actions and delivery statuses
- Template system
  - Folder-based organization for templates
  - Generic template metadata and channel-specific templates
  - Email and Telegram template definitions with content fields
- Message composition
  - Subject, HTML body, text body for email
  - Parse mode and text payload support for Telegram
  - Channel-specific rendering logic
- Delivery lifecycle tracking
  - Log sent messages
  - Track outcomes and status over time
  - Searchable delivery history
- Scheduled and operational dispatch
  - Supports delayed or timed sending patterns
  - Appropriate for onboarding, verification, and operational communication
- Retry and reliability controls
  - Delivery status records allow operational review
  - Built to support failed-send handling and delivery investigation
- Template management
  - Create, update, get, and delete templates
  - Organize templates under folders
  - Separate system templates from custom templates
- Search and auditability
  - Search by template metadata and delivery records
  - Useful for operations, debugging, and compliance-oriented platforms
- Integration with identity and challenge flows
  - Carries verification communications and account notifications
  - Acts as the platform messaging layer that other services depend on

## Documentation
[https://microcore.dev/services/notification/instance](https://microcore.dev/services/notification/instance)

## License

This project is licensed under the terms of the [MIT License](LICENSE).

Copyright © 2026 Microcore
