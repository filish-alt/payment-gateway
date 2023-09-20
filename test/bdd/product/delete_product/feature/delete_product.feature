Feature: create product
    As a user,
    I want to delete an existing product to the merchant,
    So that it can not be available for customers to purchase.

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @success
    Scenario: successful delete product
        Given I am logged in and have a permission and have existing registered product
        When I send a request to delete the product
        Then product and evry data relatted to this product should be deleted successfully

    @failure
    Scenario Outline: unsuccessful to delete a product
        Given I am logged in and have a permission and have existing registered product
        When I send a request to delete the product of othere merchant
        Then product should not be deleted with field error message "not permitted to delete this product"