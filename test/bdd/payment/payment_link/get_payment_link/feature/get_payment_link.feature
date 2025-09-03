Feature: Get Payment Link
    As a merchant or customer
    I want to get payment link details
    So that I can view or use the payment link

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And a payment link exists in the system
            | title         | description           | amount | customer_phone | customer_name | customer_email    | expires_at              | is_product_based  |   link_url               |  code  |
            | Invoice #123  | Payment for services  | 100.50 | +251912345678  | John Doe      | john@example.com  | 2055-08-28T23:59:59Z    |   YES             | https://example.com/link |  PAY123   |

    @success
    Scenario: Merchant gets payment link by ID
        Given I am logged in as a merchant user
        And I have the "get-payment-link" permission
        When I send a request to get the payment link by ID
        Then the payment link should be retrieved successfully

    @success
    Scenario: Customer gets payment link by short code
        When I send a request to get the payment link by short code "PAY123"
        Then the payment link should be retrieved successfully
        

    @failure
    Scenario: Get payment link with invalid ID should fail
        Given I am logged in as a merchant user
        And I have the "get-payment-link" permission
        When I send a request to get payment link with invalid ID "invalid-id"
        Then the request should fail with status 400

    @failure
    Scenario: Get payment link with non-existent short code should fail
        When I send a request to get the payment link by short code "NONEXISTENT"
        Then the request should fail with status 404


