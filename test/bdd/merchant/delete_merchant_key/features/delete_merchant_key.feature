Feature: Delete Merchant Key
    As a merchant,
            I want to delete an existing merchant key
                So that the merchant key is no longer available.

    Background:
        Given a merchant has been registered in the system:
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
            And I am logged in as a merchant user
            And I have the "delete-merchant-key" permission
            And I have merchant key with the following details:
                | webhook_secret                   | status |
                | 3f1d6c128a5e4c2987bd0c8a56c3d882 | ACTIVE |

    @success
    Scenario: successful delete merchant key
        When I send a request to delete the merchant key
        Then The merchant key should be deleted successfully
            And merchant logs should be registered successfully