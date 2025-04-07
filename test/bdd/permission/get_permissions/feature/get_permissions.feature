Feature: Get Permissions List
    As an user,
    I want to get the list of all possible permissions
    So that I can use them to create roles

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And A registered permission
            | name            | description     | effect | action | resource                         | fields |
            | create role     | create role     | allow  | create | payment-gateway:roles:createrole | *      |
            | delete role     | delete role     | allow  | delete | payment-gateway:roles:deleterole | *      |
            | update role     | update role     | allow  | update | payment-gateway:roles:updaterole | *      |
            | get-permissions | get-permissions | allow  | get    | payment-gateway:permissions:list | *      |
        And A role with the above permission
            | name      |
            | moderator |
        And I am logged in as a merchant user
        And I have the "get-permissions" permission

    Scenario: Should get all permissions
        When I request to get all permissions under my merchant
        Then the request should be Successful
        And I should get all permissions in my merchant
            | name            | description     | effect | action | resource                         | fields |
            | create role     | create role     | allow  | create | payment-gateway:roles:createrole | *      |
            | delete role     | delete role     | allow  | delete | payment-gateway:roles:deleterole | *      |
            | update role     | update role     | allow  | update | payment-gateway:roles:updaterole | *      |
            | get-permissions | get-permissions | allow  | get    | payment-gateway:permissions:list | *      |




