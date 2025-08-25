Feature: create product
    As a user,
    I want to add a new product to the merchant,
    So that it can be available for customers to purchase.

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And I am logged in as a merchant user
        And I have the "create-product" permission

    @success
    Scenario: successful program creation
        And I want to create a program
        And Fill out the following details about the program
            | name | description  | payment_type | amount |
            | ride | 2511234567   | ONETIME      |  5000  |
        When I send a request to create the product
        Then product should be created successfully

    @failure
    Scenario: fail product creation miss of amount for onetime type
        And I want to create a program
        And Fill out the following details about the program
            | name | description  | product_type |
            | ride | 2511234567   | ONETIME      |
        When I send a request to create the product
        Then product should be fail 

    @failure
    Scenario Outline: unsuccessful program creation
        And I want to create a program
        And Fill out the following details about the program
            | name   | description   |
            | <name> | <description> |
        When I send a request to create the product
        Then program creation should be fail with field error message "<err_msg>"
        Examples:
            | name | description      | err_msg                  |
            |      | some description | product name is required |