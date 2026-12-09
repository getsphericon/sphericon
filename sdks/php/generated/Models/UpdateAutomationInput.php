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
 * Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft's, else the liveversion's, and only publishing makes the draft live.
*/
class UpdateAutomationInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new UpdateAutomationInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return UpdateAutomationInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): UpdateAutomationInput {
        return new UpdateAutomationInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the exitEvents property value. The Event matchers that end an active enrollment early; replaces the list, omitted keeps it
     * @return array<EventMatcherInput>|null
    */
    public function getExitEvents(): ?array {
        $val = $this->getBackingStore()->get('exitEvents');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EventMatcherInput::class);
            /** @var array<EventMatcherInput>|null $val */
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
            'exitEvents' => fn(ParseNode $n) => $o->setExitEvents($n->getCollectionOfObjectValues([EventMatcherInput::class, 'createFromDiscriminatorValue'])),
            'goalEvent' => fn(ParseNode $n) => $o->setGoalEvent($n->getObjectValue([UpdateAutomationInput_goalEvent::class, 'createFromDiscriminatorValue'])),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'steps' => fn(ParseNode $n) => $o->setSteps($n->getObjectValue([AutomationPathInput::class, 'createFromDiscriminatorValue'])),
            'trigger' => fn(ParseNode $n) => $o->setTrigger($n->getObjectValue([AutomationTriggerInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the goalEvent property value. The Event matcher that ends an active enrollment as goal_reached; null removes it, omittedkeeps it
     * @return UpdateAutomationInput_goalEvent|null
    */
    public function getGoalEvent(): ?UpdateAutomationInput_goalEvent {
        $val = $this->getBackingStore()->get('goalEvent');
        if (is_null($val) || $val instanceof UpdateAutomationInput_goalEvent) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'goalEvent'");
    }

    /**
     * Gets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (422).
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the revision property value. The automation's `revision` the edit was made on (ADR 0119): the one it was read with
     * @return int|null
    */
    public function getRevision(): ?int {
        $val = $this->getBackingStore()->get('revision');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revision'");
    }

    /**
     * Gets the steps property value. The version's Steps: its root path
     * @return AutomationPathInput|null
    */
    public function getSteps(): ?AutomationPathInput {
        $val = $this->getBackingStore()->get('steps');
        if (is_null($val) || $val instanceof AutomationPathInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'steps'");
    }

    /**
     * Gets the trigger property value. What enrolls a contact; replaces the Trigger, its filter, entry policy, cooldown andEnrollment key with it, and omitted keeps it
     * @return AutomationTriggerInput|null
    */
    public function getTrigger(): ?AutomationTriggerInput {
        $val = $this->getBackingStore()->get('trigger');
        if (is_null($val) || $val instanceof AutomationTriggerInput) {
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
        $writer->writeStringValue('name', $this->getName());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeObjectValue('steps', $this->getSteps());
        $writer->writeObjectValue('trigger', $this->getTrigger());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the exitEvents property value. The Event matchers that end an active enrollment early; replaces the list, omitted keeps it
     * @param array<EventMatcherInput>|null $value Value to set for the exitEvents property.
    */
    public function setExitEvents(?array $value): void {
        $this->getBackingStore()->set('exitEvents', $value);
    }

    /**
     * Sets the goalEvent property value. The Event matcher that ends an active enrollment as goal_reached; null removes it, omittedkeeps it
     * @param UpdateAutomationInput_goalEvent|null $value Value to set for the goalEvent property.
    */
    public function setGoalEvent(?UpdateAutomationInput_goalEvent $value): void {
        $this->getBackingStore()->set('goalEvent', $value);
    }

    /**
     * Sets the name property value. What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (422).
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the revision property value. The automation's `revision` the edit was made on (ADR 0119): the one it was read with
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the steps property value. The version's Steps: its root path
     * @param AutomationPathInput|null $value Value to set for the steps property.
    */
    public function setSteps(?AutomationPathInput $value): void {
        $this->getBackingStore()->set('steps', $value);
    }

    /**
     * Sets the trigger property value. What enrolls a contact; replaces the Trigger, its filter, entry policy, cooldown andEnrollment key with it, and omitted keeps it
     * @param AutomationTriggerInput|null $value Value to set for the trigger property.
    */
    public function setTrigger(?AutomationTriggerInput $value): void {
        $this->getBackingStore()->set('trigger', $value);
    }

}
