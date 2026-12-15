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
 * A Split, as a request writes it. Its paths' weights sum to 100.
*/
class SplitStepInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SplitStepInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setConversionWindowDays(7);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SplitStepInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SplitStepInput {
        return new SplitStepInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the conversionWindowDays property value. How long after an Enrollment passes the Split its goal still counts for the Split's path, indays, 1 to 30 (ADR 0192). 7 when omitted.
     * @return int|null
    */
    public function getConversionWindowDays(): ?int {
        $val = $this->getBackingStore()->get('conversionWindowDays');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'conversionWindowDays'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'conversionWindowDays' => fn(ParseNode $n) => $o->setConversionWindowDays($n->getIntegerValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'paths' => fn(ParseNode $n) => $o->setPaths($n->getCollectionOfObjectValues([SplitPathInput::class, 'createFromDiscriminatorValue'])),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(SplitStepInput_type::class)),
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
     * Gets the paths property value. The paths, in order: two to ten. The first is the control every other path is compared with.
     * @return array<SplitPathInput>|null
    */
    public function getPaths(): ?array {
        $val = $this->getBackingStore()->get('paths');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, SplitPathInput::class);
            /** @var array<SplitPathInput>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'paths'");
    }

    /**
     * Gets the type property value. The type property
     * @return SplitStepInput_type|null
    */
    public function getType(): ?SplitStepInput_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof SplitStepInput_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('conversionWindowDays', $this->getConversionWindowDays());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeCollectionOfObjectValues('paths', $this->getPaths());
        $writer->writeEnumValue('type', $this->getType());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the conversionWindowDays property value. How long after an Enrollment passes the Split its goal still counts for the Split's path, indays, 1 to 30 (ADR 0192). 7 when omitted.
     * @param int|null $value Value to set for the conversionWindowDays property.
    */
    public function setConversionWindowDays(?int $value): void {
        $this->getBackingStore()->set('conversionWindowDays', $value);
    }

    /**
     * Sets the id property value. The Step's id; omitted, the Step is given one
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the paths property value. The paths, in order: two to ten. The first is the control every other path is compared with.
     * @param array<SplitPathInput>|null $value Value to set for the paths property.
    */
    public function setPaths(?array $value): void {
        $this->getBackingStore()->set('paths', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param SplitStepInput_type|null $value Value to set for the type property.
    */
    public function setType(?SplitStepInput_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

}
