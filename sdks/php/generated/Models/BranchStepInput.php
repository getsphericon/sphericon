<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A Branch, as a request writes it. Publish refuses it without `unknown` when a Condition countsan open or a click or tests the Enrollment's own message, and with `unknown` when none does.
*/
class BranchStepInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BranchStepInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BranchStepInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BranchStepInput {
        return new BranchStepInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'otherwise' => fn(ParseNode $n) => $o->setOtherwise($n->getObjectValue([AutomationPathInput::class, 'createFromDiscriminatorValue'])),
            'paths' => fn(ParseNode $n) => $o->setPaths($n->getCollectionOfObjectValues([BranchPathInput::class, 'createFromDiscriminatorValue'])),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(BranchStepInput_type::class)),
            'unknown' => fn(ParseNode $n) => $o->setUnknown($n->getObjectValue([AutomationPathInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the id property value. The Step's id; omitted, the Step is given one
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the otherwise property value. The path taken when no Condition holds
     * @return AutomationPathInput|null
    */
    public function getOtherwise(): ?AutomationPathInput {
        $val = $this->getBackingStore()->get('otherwise');
        if (is_null($val) || $val instanceof AutomationPathInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'otherwise'");
    }

    /**
     * Gets the paths property value. The paths, in the order their Conditions are tested: one to nine, so that with `otherwise` aBranch has at most ten (`unknown` is not counted)
     * @return array<BranchPathInput>|null
    */
    public function getPaths(): ?array {
        $val = $this->getBackingStore()->get('paths');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, BranchPathInput::class);
            /** @var array<BranchPathInput>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'paths'");
    }

    /**
     * Gets the type property value. The type property
     * @return BranchStepInput_type|null
    */
    public function getType(): ?BranchStepInput_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof BranchStepInput_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the unknown property value. The path taken when the first Condition that does not fail is unknown
     * @return AutomationPathInput|null
    */
    public function getUnknown(): ?AutomationPathInput {
        $val = $this->getBackingStore()->get('unknown');
        if (is_null($val) || $val instanceof AutomationPathInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unknown'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('otherwise', $this->getOtherwise());
        $writer->writeCollectionOfObjectValues('paths', $this->getPaths());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeObjectValue('unknown', $this->getUnknown());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the id property value. The Step's id; omitted, the Step is given one
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the otherwise property value. The path taken when no Condition holds
     * @param AutomationPathInput|null $value Value to set for the otherwise property.
    */
    public function setOtherwise(?AutomationPathInput $value): void {
        $this->getBackingStore()->set('otherwise', $value);
    }

    /**
     * Sets the paths property value. The paths, in the order their Conditions are tested: one to nine, so that with `otherwise` aBranch has at most ten (`unknown` is not counted)
     * @param array<BranchPathInput>|null $value Value to set for the paths property.
    */
    public function setPaths(?array $value): void {
        $this->getBackingStore()->set('paths', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param BranchStepInput_type|null $value Value to set for the type property.
    */
    public function setType(?BranchStepInput_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the unknown property value. The path taken when the first Condition that does not fail is unknown
     * @param AutomationPathInput|null $value Value to set for the unknown property.
    */
    public function setUnknown(?AutomationPathInput $value): void {
        $this->getBackingStore()->set('unknown', $value);
    }

}
