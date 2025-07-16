# Product Overview

This is a WireGuard Management System frontend - a web-based interface for managing WireGuard VPN infrastructure.

## Core Features

- User authentication and authorization
- Network namespace management (development/testing/production/user environments)
- WireGuard interface configuration and monitoring
- IP address pool management with CIDR allocation
- Real-time traffic statistics and monitoring
- Responsive design with modern UI

## Target Users

System administrators and DevOps engineers who need to manage WireGuard VPN configurations across multiple environments and namespaces.

## Key Business Logic

- Multi-tenant architecture with user-specific namespaces
- Environment-based network isolation (dev/test/prod/user)
- Automated IP allocation from managed pools
- JWT-based authentication with automatic token refresh
- Real-time monitoring of VPN connections and traffic