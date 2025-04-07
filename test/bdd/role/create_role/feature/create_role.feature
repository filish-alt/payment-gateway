Feature: Create role
    As an user,
    I want to create a role
    So that I can assign it to a user

    Background:
        Given I am logged in
        And a registered merchant
            | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi midia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | JD Shop       | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And a registered permission
            | name           | description    | effect | action               | resource                    | fields |
            | delete service | delete service | allow  | admin:service:delete | admin:service:deleteservice | *      |

    Scenario Outline: successfully creates a new role
        Given I want to create a role with the above permissions
            | name    |
            | my_role |
        When I send the request
        Then the role should successfully be created
        And the details of the created role should be returned
    Scenario Outline: Required fields are missing
        Given I want to create a role with the following permissions
            | name   | permissions_id   |
            | <name> | <permissions_id> |
        When I send the request
        Then my request should fail with "<message>"
        Examples:
            | permissions_id                       | name  | message                             |
            | a93fab67-1c11-4cdc-b410-f6fc728f5922 |       | role name is required               |
            |                                      | admin | at least one permission is required |
            | some-invalid-permission-id           | admin | invalid permission id               |
