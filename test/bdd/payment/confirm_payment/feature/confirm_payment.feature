Feature: Confirm Payment
    As a user
    I want to confirm payment
    So that I can process

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @Passed
    Scenario: User should successfully confirm payment
        Given I have a valid payment request
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                 | status_code | split_bill | description         | full_name    | phone_number | email           |
            | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING     | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com |
        When I send request to confirm payment
        Then My Payment should be confirmed successfully
        And The Payment status should be changed to "PROCESSING"