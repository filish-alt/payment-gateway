Feature: Update Role
    As an admin
    I want to update a role
    So that I can change the permissions given to that role

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And A role "moderator" exists with "update-product" permission
        And I am logged in as a merchant user
        And I have the "update-role" permission

    @success
    Scenario: I successfully update role
        Given I  want to update the role with the following permissions:
            | permissions_id                |
            | delete product,create product |
        When I send a request to update the role
        Then the request should be Successful

    Scenario Outline: Required fields are missing
        Given I  want to update the role with the following permissions:
            | permissions_id   |
            | <permissions_id> |
        When I send a request to update the role
        Then my request should fail with "<message>"
        Examples:
            | permissions_id                       | message                                              |
            |                                      | permissions_id: at least one permission is required. |
