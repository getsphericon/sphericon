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
 * One version of an automation's definition: what publishing makes it do (ADR 0065)
*/
class AutomationVersion implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationVersion and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationVersion
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationVersion {
        return new AutomationVersion();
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
     * Gets the exitEvents property value. The Event matchers that end an active enrollment early, as exited. Only an Event thatoccurred once the enrollment began counts; machine opens and clicks never do.
     * @return array<AutomationExitMatcher>|null
    */
    public function getExitEvents(): ?array {
        $val = $this->getBackingStore()->get('exitEvents');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationExitMatcher::class);
            /** @var array<AutomationExitMatcher>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'exitEvents'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'exitEvents' => fn(ParseNode $n) => $o->setExitEvents($n->getCollectionOfObjectValues([AutomationExitMatcher::class, 'createFromDiscriminatorValue'])),
            'goalEvent' => fn(ParseNode $n) => $o->setGoalEvent($n->getObjectValue([EventMatcher::class, 'createFromDiscriminatorValue'])),
            'number' => fn(ParseNode $n) => $o->setNumber($n->getIntegerValue()),
            'steps' => fn(ParseNode $n) => $o->setSteps($n->getObjectValue([AutomationPath::class, 'createFromDiscriminatorValue'])),
            'structuralWarnings' => fn(ParseNode $n) => $o->setStructuralWarnings($n->getCollectionOfObjectValues([AutomationStructuralWarning::class, 'createFromDiscriminatorValue'])),
            'trigger' => fn(ParseNode $n) => $o->setTrigger($n->getObjectValue([AutomationTrigger::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the goalEvent property value. The Event matcher that ends an active enrollment as goal_reached; an Event that matches it andan exit reaches the goal. Null when there is none.
     * @return EventMatcher|null
    */
    public function getGoalEvent(): ?EventMatcher {
        $val = $this->getBackingStore()->get('goalEvent');
        if (is_null($val) || $val instanceof EventMatcher) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'goalEvent'");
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
     * Gets the steps property value. The version's Steps: its root path
     * @return AutomationPath|null
    */
    public function getSteps(): ?AutomationPath {
        $val = $this->getBackingStore()->get('steps');
        if (is_null($val) || $val instanceof AutomationPath) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'steps'");
    }

    /**
     * Gets the structuralWarnings property value. Structural warnings of this exact definition. A warning alone never blocks Publish.
     * @return array<AutomationStructuralWarning>|null
    */
    public function getStructuralWarnings(): ?array {
        $val = $this->getBackingStore()->get('structuralWarnings');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationStructuralWarning::class);
            /** @var array<AutomationStructuralWarning>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'structuralWarnings'");
    }

    /**
     * Gets the trigger property value. What enrolls a contact
     * @return AutomationTrigger|null
    */
    public function getTrigger(): ?AutomationTrigger {
        $val = $this->getBackingStore()->get('trigger');
        if (is_null($val) || $val instanceof AutomationTrigger) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'trigger'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('exitEvents', $this->getExitEvents());
        $writer->writeObjectValue('goalEvent', $this->getGoalEvent());
        $writer->writeIntegerValue('number', $this->getNumber());
        $writer->writeObjectValue('steps', $this->getSteps());
        $writer->writeCollectionOfObjectValues('structuralWarnings', $this->getStructuralWarnings());
        $writer->writeObjectValue('trigger', $this->getTrigger());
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
     * Sets the exitEvents property value. The Event matchers that end an active enrollment early, as exited. Only an Event thatoccurred once the enrollment began counts; machine opens and clicks never do.
     * @param array<AutomationExitMatcher>|null $value Value to set for the exitEvents property.
    */
    public function setExitEvents(?array $value): void {
        $this->getBackingStore()->set('exitEvents', $value);
    }

    /**
     * Sets the goalEvent property value. The Event matcher that ends an active enrollment as goal_reached; an Event that matches it andan exit reaches the goal. Null when there is none.
     * @param EventMatcher|null $value Value to set for the goalEvent property.
    */
    public function setGoalEvent(?EventMatcher $value): void {
        $this->getBackingStore()->set('goalEvent', $value);
    }

    /**
     * Sets the number property value. 1 for the first version, plus one per version after it
     * @param int|null $value Value to set for the number property.
    */
    public function setNumber(?int $value): void {
        $this->getBackingStore()->set('number', $value);
    }

    /**
     * Sets the steps property value. The version's Steps: its root path
     * @param AutomationPath|null $value Value to set for the steps property.
    */
    public function setSteps(?AutomationPath $value): void {
        $this->getBackingStore()->set('steps', $value);
    }

    /**
     * Sets the structuralWarnings property value. Structural warnings of this exact definition. A warning alone never blocks Publish.
     * @param array<AutomationStructuralWarning>|null $value Value to set for the structuralWarnings property.
    */
    public function setStructuralWarnings(?array $value): void {
        $this->getBackingStore()->set('structuralWarnings', $value);
    }

    /**
     * Sets the trigger property value. What enrolls a contact
     * @param AutomationTrigger|null $value Value to set for the trigger property.
    */
    public function setTrigger(?AutomationTrigger $value): void {
        $this->getBackingStore()->set('trigger', $value);
    }

}
