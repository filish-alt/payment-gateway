Feature: create product
    As a user,
    I want to add a new product to the merchant,
    So that it can be available for customers to purchase.

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @success
    Scenario: successful program creation
        Given I am logged in and have a permission
        And I want to create a program
        And Fill out the following details about the program
            | name | description |
            | ride | 2511234567  |
        When I send a request to create the product
        Then product should be created successfully

    @failure
    Scenario Outline: unsuccessful program creation
        Given I am logged in and have a permission
        And I want to create a program
        And Fill out the following details about the program
            | name   | description   |
            | <name> | <description> |
        When I send a request to create the product
        Then program creation should be fail with field error message "<err_msg>"
        Examples:
            | name | description      | err_msg                  |
            |      | some description | product name is required |