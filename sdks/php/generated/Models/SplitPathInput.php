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
 * A path of a Split, as a request writes it
*/
class SplitPathInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SplitPathInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SplitPathInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SplitPathInput {
        return new SplitPathInput();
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
            'steps' => fn(ParseNode $n) => $o->setSteps($n->getCollectionOfObjectValues([SplitPathStepInput::class, 'createFromDiscriminatorValue'])),
            'weight' => fn(ParseNode $n) => $o->setWeight($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the id property value. The path's id; omitted, the path is given one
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
     * Gets the steps property value. The path's Steps, in order; none is a holdout, sent nothing, that goes on to the Step afterthe Split
     * @return array<SplitPathStepInput>|null
    */
    public function getSteps(): ?array {
        $val = $this->getBackingStore()->get('steps');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, SplitPathStepInput::class);
            /** @var array<SplitPathStepInput>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'steps'");
    }

    /**
     * Gets the weight property value. The path's share of the Contacts that reach the Split, a whole percentage. The weights of aSplit's paths sum to 100, or the save is refused, naming the Split.
     * @return int|null
    */
    public function getWeight(): ?int {
        $val = $this->getBackingStore()->get('weight');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'weight'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('id', $this->getId());
        $writer->writeCollectionOfObjectValues('steps', $this->getSteps());
        $writer->writeIntegerValue('weight', $this->getWeight());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the id property value. The path's id; omitted, the path is given one
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the steps property value. The path's Steps, in order; none is a holdout, sent nothing, that goes on to the Step afterthe Split
     * @param array<SplitPathStepInput>|null $value Value to set for the steps property.
    */
    public function setSteps(?array $value): void {
        $this->getBackingStore()->set('steps', $value);
    }

    /**
     * Sets the weight property value. The path's share of the Contacts that reach the Split, a whole percentage. The weights of aSplit's paths sum to 100, or the save is refused, naming the Split.
     * @param int|null $value Value to set for the weight property.
    */
    public function setWeight(?int $value): void {
        $this->getBackingStore()->set('weight', $value);
    }

}
