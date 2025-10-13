Feature: Payment Request
    As a user
    I want to send payment requests to other users
    So that I can request payment directly from other users

    Background:
        Given I am registered on the system:
            | user_id  | first_name | middle_name | last_name | email             | phone_number | wallet_id                          |
            | user-001 | John       | Doe         | Jr        | john3@example.com | +1234567893  | wallet-001-3e8395e8-c554-45b2-b87c |
            | user-002 | Jane       | Smith       | Sr        | jane3@example.com | +1234567894  | wallet-002-3e8395e8-c554-45b2-b87c |
            | user-003 | Bob        | Johnson     | III       | bob3@example.com  | +1234567895  | wallet-003-3e8395e8-c554-45b2-b87c |
        And merchants are available:
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @happy @create-payment-request
    Scenario: Successfully create payment request
        Given I am authenticated as user "user-001"
        When I create a payment request with:
            | payer_id | amount | note   | currency_code |
            | user-002 | 50.00  | Lunch! | ETB           |
        Then the payment request should be created successfully
        And the request should have status "PENDING"
        And the request amount should be "50.00"
        And the request note should be "Lunch!"
        And the requester should be "user-001"
        And the request payer should be "user-002"

    @happy @create-payment-request-default-note
    Scenario: Successfully create payment request with default note
        Given I am authenticated as user "user-001"
        When I create a payment request with:
            | payer_id | amount | currency_code |
            | user-002 | 50.00  | ETB           |
        Then the payment request should be created successfully
        And the request note should be "Payment request from John"

    @error @self-request
    Scenario: Fail to create payment request to self
        Given I am authenticated as user "user-001"
        When I create a payment request with:
            | payer_id | amount | note     | currency_code |
            | user-001 | 50.00  | Self pay | ETB           |
        Then the request should fail with status code 400
        And I should get error message "cannot request money from yourself"

    @error @invalid-payer
    Scenario: Fail to create payment request from non-existent user
        Given I am authenticated as user "user-001"
        When I create a payment request with:
            | payer_id     | amount | note    | currency_code |
            | non-existent | 50.00  | Payment | ETB           |
        Then the request should fail with status code 404
        And I should get error message "user not found"

    @error @invalid-amount
    Scenario: Fail to create payment request with invalid amount
        Given I am authenticated as user "user-001"
        When I create a payment request with:
            | payer_id | amount | note    | currency_code |
            | user-002 | 0      | Payment | ETB           |
        Then the request should fail with status code 400
        And I should get field error message "amount must be greater than 0"

    @error @missing-payer
    Scenario: Fail to create payment request without payer
        Given I am authenticated as user "user-001"
        When I create a payment request with:
            | amount | note    | currency_code |
            | 50.00  | Payment | ETB           |
        Then the request should fail with status code 400
        And I should get field error message "payer ID is required for payment request"

    @error @missing-currency
    Scenario: Fail to create payment request without currency
        Given I am authenticated as user "user-001"
        When I create a payment request with:
            | payer_id | amount | note    |
            | user-002 | 50.00  | Payment |
        Then the request should fail with status code 400
        And I should get field error message "currency ID is required"

    @error @past-expiry
    Scenario: Fail to create payment request with past expiry date
        Given I am authenticated as user "user-001"
        When I create a payment request with:
            | payer_id | amount | note    | currency_code | expires_at           |
            | user-002 | 50.00  | Payment | ETB           | 2020-01-01T00:00:00Z |
        Then the request should fail with status code 400
        And I should get field error message "expiry time must be in the future"