Feature: Get Role Details

    As an admin
    I want to be able to get details of a specific role
    So that I can view the permissions for that role

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And  the following role exist in the merchant:
            | name      | permissions                   |
            | moderator | update-product,create-product |
        And I am logged in as a merchant user
        And I have the "get-role-detail" permission

    Scenario: Get details of existing role
        Given I request the details for the role
        Then I should see the role details returned:
            | name      | permissions                   |
            | moderator | update-product,create-product |
