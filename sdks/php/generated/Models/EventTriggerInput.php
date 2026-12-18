<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Trigger that enrolls a Contact on an Event (ADR 0133), as a request writes it
*/
class EventTriggerInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EventTriggerInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setCooldownHours(1);
        $this->setEntryPolicy(new EntryPolicy('once'));
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EventTriggerInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EventTriggerInput {
        return new EventTriggerInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the cooldownHours property value. Under `again`, the least time in hours from the beginning of a contact's previous enrollmentto the next, at least one; omitted is one
     * @return int|null
    */
    public function getCooldownHours(): ?int {
        $val = $this->getBackingStore()->get('cooldownHours');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'cooldownHours'");
    }

    /**
     * Gets the enrollmentKey property value. The Enrollment key (ADR 0165): the name of a property of the triggering Event, such as`order_id`, by whose value a contact may have several active enrollments at once, one pervalue; a property name, checked for form only, and trimmed. Omitted or blank, a contact has oneactive enrollment.
     * @return string|null
    */
    public function getEnrollmentKey(): ?string {
        $val = $this->getBackingStore()->get('enrollmentKey');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enrollmentKey'");
    }

    /**
     * Gets the entryPolicy property value. Whether a contact enrolls again, after its previous enrollment ended, on a later Event or arule's enroll action; omitted is `once`
     * @return EntryPolicy|null
    */
    public function getEntryPolicy(): ?EntryPolicy {
        $val = $this->getBackingStore()->get('entryPolicy');
        if (is_null($val) || $val instanceof EntryPolicy) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'entryPolicy'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'cooldownHours' => fn(ParseNode $n) => $o->setCooldownHours($n->getIntegerValue()),
            'enrollmentKey' => fn(ParseNode $n) => $o->setEnrollmentKey($n->getStringValue()),
            'entryPolicy' => fn(ParseNode $n) => $o->setEntryPolicy($n->getEnumValue(EntryPolicy::class)),
            'filter' => fn(ParseNode $n) => $o->setFilter($n->getObjectValue([EventFilterInput::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(EventTriggerInput_kind::class)),
            'selection' => fn(ParseNode $n) => $o->setSelection($n->getObjectValue([AutomationStartSelectionInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the filter property value. The tests of the Event's own properties it must pass; omitted, every Event of the actionenrolls. Equality tests of `tag` on contact.tagged and contact.untagged must name a Tag ofthe Workspace. Equality tests of `customFieldKey` on contact.field_changed must name aCustom field of the Workspace. On a message's sent, delivery and engagement Events it mayname the Broadcast or Automation thatsent the message (`sentBy`).
     * @return EventFilterInput|null
    */
    public function getFilter(): ?EventFilterInput {
        $val = $this->getBackingStore()->get('filter');
        if (is_null($val) || $val instanceof EventFilterInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'filter'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return EventTriggerInput_kind|null
    */
    public function getKind(): ?EventTriggerInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof EventTriggerInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the selection property value. The selected System or customer Event, as a request writes it.
     * @return AutomationStartSelectionInput|null
    */
    public function getSelection(): ?AutomationStartSelectionInput {
        $val = $this->getBackingStore()->get('selection');
        if (is_null($val) || $val instanceof AutomationStartSelectionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'selection'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('cooldownHours', $this->getCooldownHours());
        $writer->writeStringValue('enrollmentKey', $this->getEnrollmentKey());
        $writer->writeEnumValue('entryPolicy', $this->getEntryPolicy());
        $writer->writeObjectValue('filter', $this->getFilter());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('selection', $this->getSelection());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the cooldownHours property value. Under `again`, the least time in hours from the beginning of a contact's previous enrollmentto the next, at least one; omitted is one
     * @param int|null $value Value to set for the cooldownHours property.
    */
    public function setCooldownHours(?int $value): void {
        $this->getBackingStore()->set('cooldownHours', $value);
    }

    /**
     * Sets the enrollmentKey property value. The Enrollment key (ADR 0165): the name of a property of the triggering Event, such as`order_id`, by whose value a contact may have several active enrollments at once, one pervalue; a property name, checked for form only, and trimmed. Omitted or blank, a contact has oneactive enrollment.
     * @param string|null $value Value to set for the enrollmentKey property.
    */
    public function setEnrollmentKey(?string $value): void {
        $this->getBackingStore()->set('enrollmentKey', $value);
    }

    /**
     * Sets the entryPolicy property value. Whether a contact enrolls again, after its previous enrollment ended, on a later Event or arule's enroll action; omitted is `once`
     * @param EntryPolicy|null $value Value to set for the entryPolicy property.
    */
    public function setEntryPolicy(?EntryPolicy $value): void {
        $this->getBackingStore()->set('entryPolicy', $value);
    }

    /**
     * Sets the filter property value. The tests of the Event's own properties it must pass; omitted, every Event of the actionenrolls. Equality tests of `tag` on contact.tagged and contact.untagged must name a Tag ofthe Workspace. Equality tests of `customFieldKey` on contact.field_changed must name aCustom field of the Workspace. On a message's sent, delivery and engagement Events it mayname the Broadcast or Automation thatsent the message (`sentBy`).
     * @param EventFilterInput|null $value Value to set for the filter property.
    */
    public function setFilter(?EventFilterInput $value): void {
        $this->getBackingStore()->set('filter', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param EventTriggerInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?EventTriggerInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the selection property value. The selected System or customer Event, as a request writes it.
     * @param AutomationStartSelectionInput|null $value Value to set for the selection property.
    */
    public function setSelection(?AutomationStartSelectionInput $value): void {
        $this->getBackingStore()->set('selection', $value);
    }

}
