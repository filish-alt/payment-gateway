Feature: Initializa new payment
    As a user
    I want to initialize a new payment
    So that I can pay for my order

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    # @Passed
    # Scenario: Merchant should Initialize a new payment Successfully
    #     Given I am logged in as a merchant user
    #     And I have the "create-payment-intent" permission
    #     And I Fill out the following payment and customer details
    #         | amount | currency | merchant            | bill_ref_no | return_url                 | call_back_url                 | split_bill | description         | full_name    | phone_number | email           |
    #         | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | YES        | test payment intent | abebe kebede | 251944444444 | abebe@gmail.com |
    #     When I send a request to initialize a new payment
    #     Then Payment should be initialized successfully

    # @Passed
    # Scenario: User Should initialize a new payment Successfully
    #     Given I Fill out the following payment and customer details
    #         | amount | currency | merchant            | bill_ref_no | return_url                 | call_back_url                 | split_bill | description         | full_name    | phone_number | email           |
    #         | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com |
    #     When I send request to initialize payment
    #     Then Payment should be initialized successfully

    @Failed
    Scenario: Initialize a new payment with invalid data should fail
        Given I am logged in as a merchant user
        And I have the "create-payment-intent" permission
        And I Fill out the following payment and customer details
            | amount   | currency   | merchant   | bill_ref_no   | return_url   | call_back_url   | split_bill   | description   | full_name   | phone_number   | email   |
            | <amount> | <currency> | <merchant> | <bill_ref_no> | <return_url> | <call_back_url> | <split_bill> | <description> | <full_name> | <phone_number> | <email> |
        When I send a request to initialize a new payment
        Then Payment should be failed to initialize
        And The error message should be "<message>"

        Examples:
            | amount | bill_ref_no | return_url                 | call_back_url                | split_bill | description         | full_name    | phone_number | email           | message                                  |
            | -100   | 123123      | https://example.com/return | https://example.com/callback | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com | value must be greater than or equal to 1 |
            | 100    | 123123      | https://example.com/return | https://example.com/callback | TEST       | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com | split bill must be YES or NO             |
            | 100    | 123123      | https://example.com/return | https://example.com/callback |            | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com | split bill is required                   |
            | 100    | 123123      | https://example.com/return | https://example.com/callback | YES        | test payment intent | abebe kebede |              | abebe@gmail.com | phone number is required                 |
            | 100    | 123123      | https://example.com/return | https://example.com/callback | YES        | test payment intent | abebe kebede | 251951109000 | abebe           | invalid email provided                   |
            | 100    | 123123      | https://example.com/return | https://example.com/callback | YES        | test payment intent | abebe kebede | 47485773     | abebe@gmail.com | invalid phone number                     |
            | 100    | 123123      | xample                     | https://example.com/callback | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com | invalid return url provided              |
            | 100    | 123123      | https://example.com/return | xample                       | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com | invalid callback url provided            |


