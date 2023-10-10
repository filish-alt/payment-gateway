Feature: Get Permissions List
    As an user,
    I want to get the list of all possible permissions
    So that I can use them to create roles

    Background:
        Given I am logged in
        And I have a registered permission under domain "corporate"
            | name           | description    | effect | action               | resource                    | fields |
            | delete service | delete service | allow  | admin:service:delete | admin:service:deleteservice | *      |
        And a registered permission under corporate "corporate_1"
            | name           | description    | effect | action               | resource                    | fields |
            | create service | create service | allow  | admin:service:create | admin:service:createservice | *      |

    Scenario Outline: I get all permissions
        When I request to get all permissions under my corporate
        Then the request should be Successful
        And I should get all permissions in my corporate
            | name           | description    | effect | action               | resource                    | fields |
            | delete service | delete service | allow  | admin:service:delete | admin:service:deleteservice | *      |
            | create service | create service | allow  | admin:service:create | admin:service:createservice | *      |


