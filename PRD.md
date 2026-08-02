# Product Requirements Document

# Gudangin WMS

## 1. Product Vision

Gudangin is a warehouse management system designed specifically for small and medium businesses to simplify inventory operations and improve stock visibility.

---

## 2. Problem Statement

Many SMEs still manage inventory using:

* Excel spreadsheets
* Manual bookkeeping
* WhatsApp notes
* Paper-based stock cards

This causes:

* Stock discrepancies
* Lost inventory
* Slow reporting
* Human errors
* Poor visibility across warehouses

---

## 3. Goals

* Provide real-time inventory visibility.
* Reduce stock inaccuracies.
* Simplify warehouse operations.
* Improve reporting capabilities.

---

## 4. Target Users

### Owner

* View stock reports.
* Monitor business inventory.

### Admin

* Manage master data.
* Create transactions.

### Warehouse Staff

* Receive goods.
* Issue goods.
* Perform stock checks.

---

## 5. Core Modules

### Master Data

* Supplier
* Customer
* Product
* Warehouse

### Inventory

* Inbound
* Outbound
* Stock Mutation

### Reporting

* Current Stock
* Product History
* Warehouse Reports

---

## 6. Functional Requirements

### Authentication

* Login
* Logout
* JWT authentication

### User Management

* Roles
* Permissions

### Inventory

* Create inbound transaction
* Create outbound transaction
* Update stock automatically

### Reporting

* Export PDF
* Export Excel

---

## 7. Non-Functional Requirements

| Category     | Requirement             |
| ------------ | ----------------------- |
| Performance  | API response < 300 ms   |
| Security     | JWT Authentication      |
| Scalability  | Multi warehouse support |
| Reliability  | Daily database backup   |
| Availability | 99% uptime              |

---

## 8. Future Features

### Phase 2

* Dashboard analytics
* Low stock alerts
* Email notifications
* Barcode scanning

### Phase 3

* Purchase Orders
* Sales Orders
* Supplier portal
* Customer portal

### Phase 4

* Mobile application
* Multi company support
* Accounting integration

---

## 9. Success Metrics

* Reduce stock discrepancies by 80%.
* Generate reports within 5 seconds.
* Support 100,000+ stock movements.
* Handle multiple warehouses.

---

## 10. MVP Scope

Included:

* Product Management
* Supplier Management
* Warehouse Management
* Inbound
* Outbound
* Stock Reports

Excluded:

* Accounting
* Purchasing
* Sales
* Mobile Apps
