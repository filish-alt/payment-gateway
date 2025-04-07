Feature: Revoke role
    As a user
    I want to revoke a role from a user
    So that I can remove permissions from users

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And A role "moderator" exists with "update-product" permission
        And User "Alice" has role "moderator"
        And I am logged in as a merchant user
        And I have the "revoke-role" permission

    Scenario: Revoke a role from a user
        When I revoke the role "moderator" from user "Alice"
        Then user "Alice" should not have the role "moderator"
        And user "Alice" should not be able to "update-product"

