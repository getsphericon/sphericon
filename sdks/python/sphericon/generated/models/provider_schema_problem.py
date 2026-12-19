from enum import Enum

class ProviderSchemaProblem(str, Enum):
    DoesNotCompile = "doesNotCompile",
    TooLarge = "tooLarge",
    RootNotObject = "rootNotObject",
    RootNotClosed = "rootNotClosed",
    PropertyNotString = "propertyNotString",
    PropertyNameNotPlain = "propertyNameNotPlain",
    RequiredNotDeclared = "requiredNotDeclared",

