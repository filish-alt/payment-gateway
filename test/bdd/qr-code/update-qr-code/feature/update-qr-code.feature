Feature: Update QR Code
    As a merchant
    I want to update my existing QR codes
    So that I can modify their properties and keep them relevant for my business

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And the merchant has an existing wallet
            | name     | description       | type |
            | Delivery | For delivery gigs | GIG  |
        And a valid QR code exists for the wallet
            | amount | type   | name        | description               |
            | 100.00 | STATIC | Original QR | Original description text |
        And I am logged in as a merchant user with "update-qr-code" permissions

    Scenario: Successfully update QR code amount for STATIC QR code
        When I update the QR code with details
            | amount |
            | 250.50 |
        Then the QR code should be updated successfully
        And the QR code amount should be "250.50"

    Scenario: Successfully update QR code status
        When I update the QR code with details
            | status   |
            | INACTIVE |
        Then the QR code should be updated successfully
        And the QR code status should be "INACTIVE"

    Scenario: Successfully update QR code name and description
        When I update the QR code with details
            | name            | description              |
            | Updated QR Name | Updated description text |
        Then the QR code should be updated successfully
        And the QR code name should be "Updated QR Name"
        And the QR code description should be "Updated description text"

    Scenario: Successfully update QR code expiration date
        When I update the QR code with details
            | expires_at           |
            | 2026-12-31T23:59:59Z |
        Then the QR code should be updated successfully
        And the QR code expiration should be "2026-12-31T23:59:59Z"

    Scenario: Successfully update multiple QR code properties
        When I update the QR code with details
            | amount | status | name            | description                   | expires_at           |
            | 500.00 | ACTIVE | Multi-Update QR | QR code with multiple updates | 2026-06-15T12:00:00Z |
        Then the QR code should be updated successfully
        And the QR code amount should be "500.00"
        And the QR code status should be "ACTIVE"
        And the QR code name should be "Multi-Update QR"
        And the QR code description should be "QR code with multiple updates"
        And the QR code expiration should be "2026-06-15T12:00:00Z"

    Scenario: Fail to update QR code with invalid status
        When I update the QR code with details
            | status  |
            | INVALID |
        Then the request should fail with "status must be either ACTIVE or INACTIVE" error

    Scenario: Fail to update QR code with past expiration date
        When I update the QR code with details
            | expires_at           |
            | 2020-01-01T00:00:00Z |
        Then the request should fail with "expires_at must be after current time" error

