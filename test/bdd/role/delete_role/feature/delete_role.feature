Feature: Delete Role
    As a user,
    i want to delete a role
    So that I can remove the role from the system
    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And A registered permission
            | name        | description | effect | action | resource                         | fields |
            | create role | create role | allow  | create | payment-gateway:roles:createrole | *      |
            | delete role | delete role | allow  | delete | payment-gateway:roles:deleterole | *      |
        And A role with the above permission
            | name  |
            | admin |
        And I am logged in as a merchant user
        And I have the "delete-role" permission

    @success
    Scenario Outline: Successfully Delete Role
        Given I want to delete "admin" role
        When I send a request to delete the role
        Then the role should be deleted

