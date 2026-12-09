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
 * One version of a Rule's definition (ADR 0065): its Trigger events, Condition and Actions
*/
class RuleVersion implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RuleVersion and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RuleVersion
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RuleVersion {
        return new RuleVersion();
    }

    /**
     * Gets the actions property value. The Rule's ordered Actions
     * @return array<RuleAction>|null
    */
    public function getActions(): ?array {
        $val = $this->getBackingStore()->get('actions');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, RuleAction::class);
            /** @var array<RuleAction>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'actions'");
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
     * Gets the condition property value. The Contact must match this condition for the Rule to fire; an empty group matches every Contact
     * @return RuleCondition|null
    */
    public function getCondition(): ?RuleCondition {
        $val = $this->getBackingStore()->get('condition');
        if (is_null($val) || $val instanceof RuleCondition) {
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
            'actions' => fn(ParseNode $n) => $o->setActions($n->getCollectionOfObjectValues([RuleAction::class, 'createFromDiscriminatorValue'])),
            'condition' => fn(ParseNode $n) => $o->setCondition($n->getObjectValue([RuleCondition::class, 'createFromDiscriminatorValue'])),
            'number' => fn(ParseNode $n) => $o->setNumber($n->getIntegerValue()),
            'triggerEvents' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setTriggerEvents($val);
            },
        ];
    }

    /**
     * Gets the number property value. 1 for the first version, plus one per version after it
     * @return int|null
    */
    public function getNumber(): ?int {
        $val = $this->getBackingStore()->get('number');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'number'");
    }

    /**
     * Gets the triggerEvents property value. The Event actions that make the Rule fire; any one of them does
     * @return array<string>|null
    */
    public function getTriggerEvents(): ?array {
        $val = $this->getBackingStore()->get('triggerEvents');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'triggerEvents'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('actions', $this->getActions());
        $writer->writeObjectValue('condition', $this->getCondition());
        $writer->writeIntegerValue('number', $this->getNumber());
        $writer->writeCollectionOfPrimitiveValues('triggerEvents', $this->getTriggerEvents());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the actions property value. The Rule's ordered Actions
     * @param array<RuleAction>|null $value Value to set for the actions property.
    */
    public function setActions(?array $value): void {
        $this->getBackingStore()->set('actions', $value);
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
     * Sets the condition property value. The Contact must match this condition for the Rule to fire; an empty group matches every Contact
     * @param RuleCondition|null $value Value to set for the condition property.
    */
    public function setCondition(?RuleCondition $value): void {
        $this->getBackingStore()->set('condition', $value);
    }

    /**
     * Sets the number property value. 1 for the first version, plus one per version after it
     * @param int|null $value Value to set for the number property.
    */
    public function setNumber(?int $value): void {
        $this->getBackingStore()->set('number', $value);
    }

    /**
     * Sets the triggerEvents property value. The Event actions that make the Rule fire; any one of them does
     * @param array<string>|null $value Value to set for the triggerEvents property.
    */
    public function setTriggerEvents(?array $value): void {
        $this->getBackingStore()->set('triggerEvents', $value);
    }

}
