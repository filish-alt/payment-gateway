Feature: Get Payment Link
    As a merchant or customer
    I want to get payment link details
    So that I can view or use the payment link

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And a currency exists in the system
            | name | code | status |
            | ETB  | ETB  | ACTIVE |
        And a wallet exists for the merchant
        And a payment link exists in the system
            | title         | description           | amount | short_code | status | customer_phone | customer_name | customer_email    |
            | Invoice #123  | Payment for services  | 100.50 | PAY123     | ACTIVE | +251912345678  | John Doe      | john@example.com  |

    @success
    Scenario: Merchant gets payment link by ID
        Given I am logged in as a merchant user
        And I have the "get-payment-link" permission
        When I send a request to get the payment link by ID
        Then the payment link should be retrieved successfully
        And the response should contain the complete payment link details

    @success
    Scenario: Customer gets payment link by short code
        When I send a request to get the payment link by short code "PAY123"
        Then the payment link should be retrieved successfully
        And the response should contain the customer-facing payment link details

    @failure
    Scenario: Get payment link with invalid ID should fail
        Given I am logged in as a merchant user
        And I have the "get-payment-link" permission
        When I send a request to get payment link with invalid ID "invalid-id"
        Then the request should fail with status 400
        And the error message should contain "invalid"

    @failure
    Scenario: Get payment link with non-existent short code should fail
        When I send a request to get the payment link by short code "NONEXISTENT"
        Then the request should fail with status 404
        And the error message should contain "not found"

    @failure
    Scenario: Get inactive payment link by short code should show access denied
        Given a payment link exists with status "INACTIVE"
            | title        | description  | amount | short_code | status   |
            | Inactive Link| Test link    | 50.00  | INACTIVE1  | INACTIVE |
        When I send a request to get the payment link by short code "INACTIVE1"
        Then the payment link should be retrieved successfully
        And the response should indicate the link is not accessible

