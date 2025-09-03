Feature: Initiate Payment From Link
    As a customer
    I want to initiate payment from a payment link
    So that I can complete my payment

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @success
    Scenario: Initiate payment from link with customer details
        Given a payment link exists without pre-bound customer
            | title         | description           | total_amount | code       | status |  link_url                  | is_product_based | expires_at            |
            | Invoice #123  | Payment for services  | 100.50 | PAY123     | ACTIVE |  https://example.com/link  |  YES             | 2055-08-28T23:59:59Z  |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email    |
            | +251912345678  | John Doe      | john@example.com  |
        Then the payment should be initiated successfully
        And a payment intent should be created
    
    @success
    Scenario: Initiate payment from link with pre-bound customer
        Given a payment link exists with pre-bound customer
            | title         | description           | total_amount | code | status |      customer_phone | customer_name | customer_email | is_product_based | link_url                | expires_at  |
            | Invoice #124  | Payment for services  | 200.00 | PAY124     | ACTIVE | +251912345678     | KUKU Doe      | john@example.com  |  NO              | https://example.com/link| 2055-08-28T23:59:59Z |
        When I initiate payment without providing customer details 
        Then the payment should be initiated successfully
        And a payment intent should be created

    @failure
    Scenario: Initiate payment from expired link should fail
        Given a payment link exists without pre-bound customer
            | title         | description           | total_amount |   code     | status | expires_at           | is_product_based | link_url  |
            | Invoice #125  | Payment for services  | 150.00 | PAY125     | ACTIVE | 2020-01-01T00:00:00Z |  YES             | https://example.com/link|
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email    |
            | +251912345678  | John Doe      | john@example.com  |
        Then the payment initiation should fail
      

    @failure
    Scenario: Initiate payment from inactive link should fail
        Given a payment link exists without pre-bound customer
            | title         | description           | total_amount |  code      | status     | expires_at           | is_product_based | link_url                 |
            | InvoicE #126  | Payment for services  | 75.00  | PAY126     | INACTIVE | 2055-01-01T00:00:00Z |  YES             | https://example.com/link |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email    |
            | +251912345678  | John Doe      | john@example.com  |
        Then the payment initiation should fail
    

    @failure
    Scenario: Initiate payment without required customer details should fail
        Given a payment link exists without pre-bound customer
            | title         | description           | total_amount |  code      | status    |expires_at          | is_product_based | link_url |   
            | Invoice #128  | Payment for services  | 100.00 | PAY128     | ACTIVE |2055-01-01T00:00:00Z| NO               |https://example.com/link|
        When I initiate payment with incomplete customer details
            | customer_name |
            | John Doe      |
        Then the payment initiation should fail

    @failure
    Scenario: Initiate payment from link that has reached max usage limit should fail
        Given a payment link exists with max usage limit
            | title         | description           | total_amount | code       | status | link_url                  | is_product_based | expires_at            | max_usage |
            | Invoice #129  | Payment for services  | 50.00        | PAY129     | ACTIVE | https://example.com/link  | NO               | 2055-08-28T23:59:59Z  | 2         |
        And the payment link has already reached its maximum usage
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email    |
            | +251912345678  | John Doe      | john@example.com  |
        Then the payment initiation should fail
      
       
