Feature: Update Payment Link
    As a merchant
    I want to update payment links
    So that I can modify their details as needed

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And a currency exists in the system
            | name | code | status |
            | ETB  | ETB  | ACTIVE |
        And a wallet exists for the merchant
        And a payment link exists in the system
            | title         | description           | amount | short_code | status |
            | Invoice #123  | Payment for services  | 100.50 | PAY123     | ACTIVE |
        And I am logged in as a merchant user
        And I have the "update-payment-link" permission

    @success
    Scenario: Successfully update payment link title and description
        When I update the payment link with the following details
            | title              | description               |
            | Updated Invoice #123| Updated payment description |
        Then the payment link should be updated successfully
        And the response should contain the updated payment link details

    @success
    Scenario: Successfully update payment link status
        When I update the payment link with the following details
            | status   |
            | INACTIVE |
        Then the payment link should be updated successfully
        And the response should show status as "INACTIVE"

    @success
    Scenario: Successfully update payment link expiration
        When I update the payment link with the following details
            | expires_at              |
            | 2025-12-31T23:59:59Z   |
        Then the payment link should be updated successfully
        And the response should show the updated expiration date

    @success
    Scenario: Update multiple fields at once
        When I update the payment link with the following details
            | title              | description               | status   | expires_at              |
            | Multi Update Test  | Updated description       | INACTIVE | 2025-06-30T23:59:59Z   |
        Then the payment link should be updated successfully
        And the response should contain all updated fields

    @failure
    Scenario: Update payment link with invalid expiration date should fail
        When I update the payment link with the following details
            | expires_at           |
            | 2020-01-01T00:00:00Z |
        Then the payment link update should fail
        And the error message should contain "expires_at must be in the future"

    @failure
    Scenario: Update non-existent payment link should fail
        When I try to update a payment link with ID "00000000-0000-0000-0000-000000000000"
        Then the request should fail with status 404
        And the error message should contain "not found"

    @failure
    Scenario: Update payment link without permission should fail
        Given I do not have the "update-payment-link" permission
        When I update the payment link with the following details
            | title             |
            | Unauthorized Test |
        Then the request should fail with status 403
        And the error message should contain "permission"

