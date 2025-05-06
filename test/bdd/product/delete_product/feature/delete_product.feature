Feature: Delete product
    As a user,
    I want to delete an existing product to the merchant,
    So that it can not be available for customers to purchase.

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And I am logged in as a merchant user
        And I have the "delete-product" permission
        And I have products with the following details:
            | name            | upgrade_policy | description       | status |
            | Betemezmur      | ADDED          | mezmur streaming  | ACTIVE |
            | sewasew         | ADDED          | music streaming   | ACTIVE |
            | sewasew podcast | ADDED          | podcast streaming | ACTIVE |
        And I have a permission and have existing registered product with the following subscription plan:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |

    @success
    Scenario: successful delete product
        When I send a request to delete the product
        Then product and evry data relatted to this product should be deleted successfully

    @failure
    Scenario Outline: unsuccessful to delete a product
        When I send a request to delete the product of other merchant
        Then product should not be deleted with field error message "not permitted to delete this product"