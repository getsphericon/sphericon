<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class ProviderSchemaProblem extends Enum {
    public const DOES_NOT_COMPILE = "doesNotCompile";
    public const TOO_LARGE = "tooLarge";
    public const ROOT_NOT_OBJECT = "rootNotObject";
    public const ROOT_NOT_CLOSED = "rootNotClosed";
    public const PROPERTY_NOT_STRING = "propertyNotString";
    public const PROPERTY_NAME_NOT_PLAIN = "propertyNameNotPlain";
    public const REQUIRED_NOT_DECLARED = "requiredNotDeclared";
}
