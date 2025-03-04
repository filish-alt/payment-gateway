Feature: Get User Permissions Within Tenant
    As an user,
    I want to get the list of all permissions i have within a tenant
    So that I can manage the tenant

    Background:
        Given There is a registered permission
            | name                  | description           | effect | action              | resource                    | fields |
            | get-list-of-merchants | get list of merchants | allow  | admin:merchant:list | admin:merchant:get-merchant | *      |
        And I am logged in as a system user and have the above permission
    @success
    Scenario Outline: successfully get the user permission within tenant
        Given I request to get the my permissions
        Then The Request should be successful