<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A path of a Branch: the Condition that sends an Enrollment down it and its Steps
*/
class BranchPath implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BranchPath and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BranchPath
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BranchPath {
        return new BranchPath();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the condition property value. The Condition an Enrollment takes the path on, when no path above it is taken
     * @return BranchCondition|null
    */
    public function getCondition(): ?BranchCondition {
        $val = $this->getBackingStore()->get('condition');
        if (is_null($val) || $val instanceof BranchCondition) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'condition'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'condition' => fn(ParseNode $n) => $o->setCondition($n->getObjectValue([BranchCondition::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'steps' => fn(ParseNode $n) => $o->setSteps($n->getCollectionOfObjectValues([PathStep::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the id property value. The path's id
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
     * Gets the steps property value. The path's Steps, in order; none goes on to the Step after the Branch
     * @return array<PathStep>|null
    */
    public function getSteps(): ?array {
        $val = $this->getBackingStore()->get('steps');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, PathStep::class);
            /** @var array<PathStep>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'steps'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('condition', $this->getCondition());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeCollectionOfObjectValues('steps', $this->getSteps());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the condition property value. The Condition an Enrollment takes the path on, when no path above it is taken
     * @param BranchCondition|null $value Value to set for the condition property.
    */
    public function setCondition(?BranchCondition $value): void {
        $this->getBackingStore()->set('condition', $value);
    }

    /**
     * Sets the id property value. The path's id
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the steps property value. The path's Steps, in order; none goes on to the Step after the Branch
     * @param array<PathStep>|null $value Value to set for the steps property.
    */
    public function setSteps(?array $value): void {
        $this->getBackingStore()->set('steps', $value);
    }

}
