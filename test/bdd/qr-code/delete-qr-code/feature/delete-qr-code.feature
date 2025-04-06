Feature: QR-Code Deletion
    As a merchant
    I want to delete qr-code
    So that I can manage my qr-code structure

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And the merchant has an existing wallet
            | name     | description       | type |
            | Delivery | For delivery gigs | GIG  |
        And a valid QR code exists for the wallet
            | amount | type   |
            | 100.00 | STATIC |
        And I am logged in as a merchant user with "delete-qr-code" permissions

    Scenario: Successfully delete a qr-code
        When I send a DELETE request for the qr-code
        Then the qr-code should be deleted

    Scenario: Attempt to delete non-existent qr-code
        When I send a DELETE request for the qr-code
        And I send a DELETE request for the qr-code again
        Then the request should fail with "qr-code not found" error