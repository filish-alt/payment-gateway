Feature: List company users with roles

    As a user
    I want to get the list of company users with their roles
    So that I can see details about users and their permissions

    Background:
        Given A merchant is registered
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And the following users are registered in company
            | name     |
            | John Doe |
            | Jane Doe |
        And the following roles exist in company
            | role   | permissions                |
            | admin  | delete users               |
            | editor | create, read, update users |
        And the users "Jane Doe" has "admin" role
        And the users "John Doe" has "editor" role
        And I am logged in as a merchant user
        And I have the "list-users" permission

    Scenario: List company users with roles
        When I request the list of users with roles for company
        Then I should see a list of users with their details and assigned roles