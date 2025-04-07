Feature: Assign Role

    As a user
    I want to assign a role to a user
    So that I can grant permissions to users

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And A registered permission is available
            | name        | description | effect | action | resource                | fields |
            | update-role | update role | allow  | update | payment-gateway:roles:* | *      |
        And A role "moderator" with permission "update-role" exists
        And I am logged in as a merchant user
        And I have the "assign-role" permission
        And The following users are registered
            | name  |
            | Alice |

    Scenario: Assign a role to a user
        When I assign the role "moderator" to user "Alice"
        Then user "Alice" should have the role "moderator"
    