Feature: Initiate Payment From Link
    As a customer
    I want to initiate payment from a payment link
    So that I can complete my payment

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @success
    Scenario: Initiate payment from link with customer details
        Given a payment link exists without pre-bound customer
            | title   | description          | total_amount | code   | status | link_url                 | is_product_based |
            | Invoice | Payment for services | 100.50       | PAY123 | ACTIVE | https://example.com/link | YES              |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email   | amount |
            | +251912345678  | John Doe      | john@example.com | 0      |
        Then the payment should be initiated successfully
        And a payment intent should be created

    @success
    Scenario: Initiate payment from link with pre-bound customer
        Given a payment link exists with pre-bound customer
            | title   | description          | total_amount | code   | status | customer_phone | customer_name | customer_email   | link_url                 |
            | Invoice | Payment for services | 200.00       | PAY124 | ACTIVE | +251912345678  | KUKU Doe      | john@example.com | https://example.com/link |
        When I initiate payment without providing customer details
        Then the payment should be initiated successfully
        And a payment intent should be created

    @failure
    Scenario: Initiate payment from expired link should fail
        Given a payment link exists without pre-bound customer
            | title   | description          | total_amount | code   | status | expires_at           | link_url                 |
            | Invoice | Payment for services | 150.00       | PAY125 | ACTIVE | 2020-01-01T00:00:00Z | https://example.com/link |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email   | amount |
            | +251912345678  | John Doe      | john@example.com | 0      |
        Then the payment initiation should fail

    @custom-amount @success
    Scenario: Successfully initiate payment from dynamic amount link with custom amount
        Given a payment link exists without pre-bound customer
            | title   | description          | total_amount | code   | status | link_url                 |
            | Invoice | Payment for services | 0            | PAY125 | ACTIVE | https://example.com/link |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email   | amount |
            | +251912345678  | John Doe      | john@example.com | 150.75 |
        Then the request should succeed with status code 200
        And the payment intent should have amount "150.75"

    @custom-amount @success
    Scenario: Successfully initiate payment from fixed amount link
        Given a payment link exists without pre-bound customer
            | title   | description          | total_amount | code   | status | link_url                 |
            | Invoice | Payment for services | 100          | PAY125 | ACTIVE | https://example.com/link |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email   | amount |
            | +251912345678  | John Doe      | john@example.com | 100    |
        Then the request should succeed with status code 200
        And the payment intent should have amount "100.00"

    @custom-amount @failure
    Scenario: Fail to initiate payment from fixed amount link with different amount
        Given a payment link exists without pre-bound customer
            | title   | description          | total_amount | code   | status | link_url                 |
            | Invoice | Payment for services | 100          | PAY125 | ACTIVE | https://example.com/link |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email   | amount |
            | +251912345678  | John Doe      | john@example.com | 150    |
        Then the request should fail with status code 400
        And I should get error message "amount cannot be modified for fixed amount QR codes"

    @custom-amount @failure
    Scenario: Fail to initiate payment from dynamic amount link with zero amount
        Given a payment link exists without pre-bound customer
            | title   | description          | total_amount | code   | status | link_url                 |
            | Invoice | Payment for services | 0            | PAY125 | ACTIVE | https://example.com/link |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email   | amount |
            | +251912345678  | John Doe      | john@example.com | 0      |
        Then the request should fail with status code 400
        And I should get error message "amount is required and must be greater than zero for flexible amount payment links"

    @custom-amount @failure
    Scenario: Fail to initiate payment from dynamic amount link with negative amount
        Given a payment link exists without pre-bound customer
            | title   | description          | total_amount | code   | status | link_url                 |
            | Invoice | Payment for services | 0            | PAY125 | ACTIVE | https://example.com/link |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email   | amount |
            | +251912345678  | John Doe      | john@example.com | -50    |
        Then the request should fail with status code 400
        And I should get error message "amount is required and must be greater than zero for flexible amount payment links"

    @failure
    Scenario: Initiate payment from inactive link should fail
        Given a payment link exists without pre-bound customer
            | title   | description          | total_amount | code   | status   | link_url                 |
            | InvoicE | Payment for services | 75.00        | PAY126 | INACTIVE | https://example.com/link |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email   | amount |
            | +251912345678  | John Doe      | john@example.com | 0      |
        Then the payment initiation should fail

    @failure
    Scenario: Initiate payment without required customer details should fail
        Given a payment link exists without pre-bound customer
            | title   | description          | total_amount | code   | status | link_url                 |
            | Invoice | Payment for services | 100.00       | PAY128 | ACTIVE | https://example.com/link |
        When I initiate payment with incomplete customer details
            | customer_name | amount |
            | John Doe      | 0      |
        Then the payment initiation should fail

    @failure
    Scenario: Initiate payment from link that has reached max usage limit should fail
        Given a payment link exists with max usage limit
            | title   | description          | total_amount | code   | status | link_url                 | max_usage |
            | Invoice | Payment for services | 50.00        | PAY129 | ACTIVE | https://example.com/link | 2         |
        And the payment link has already reached its maximum usage
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email   | amount |
            | +251912345678  | John Doe      | john@example.com | 0      |
        Then the payment initiation should fail


