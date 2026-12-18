<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Trigger that enrolls a Contact on an Event (ADR 0133): its action, and an optional filter onthat Event's own properties, so `order.completed` where `status` is `paid` starts on paid ordersonly. An Event that fails the filter is no entry: it enrolls no one and is not a skipped entry.
*/
class EventTrigger implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EventTrigger and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EventTrigger
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EventTrigger {
        return new EventTrigger();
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
     * Gets the cooldownHours property value. Under `again`, the least time in hours from the beginning of a contact's previous enrollmentto the next; an entry sooner is skipped as `cooldown`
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
     * Gets the enrollmentKey property value. The Enrollment key (ADR 0165): a property of the triggering Event, such as `order_id`, bywhose value a contact may have several active enrollments at once, one per value; the entrypolicy and the cooldown count per value. An Event without the property enrolls no one and isskipped as `no_enrollment_key`; a contact has at most 10 active enrollments and 10 begun in aday, past which an entry is skipped as `enrollment_ceiling`. An exit or goal Event carrying theproperty ends only the enrollment of its value. Empty, a contact has one active enrollment.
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
     * Gets the entryPolicy property value. Whether a contact enrolls again, after its previous enrollment ended, on a later Event or arule's enroll action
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
            'filter' => fn(ParseNode $n) => $o->setFilter($n->getObjectValue([EventFilter::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(EventTrigger_kind::class)),
            'selection' => fn(ParseNode $n) => $o->setSelection($n->getObjectValue([AutomationStartSelection::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the filter property value. The tests of the Event's own properties it must pass; absent, every Event of the actionenrolls. Equality tests of `tag` on contact.tagged and contact.untagged must name a Tag ofthe Workspace. Equality tests of `customFieldKey` on contact.field_changed must name aCustom field of the Workspace. On a message's sent, delivery and engagement Events it mayname the Broadcast or Automation thatsent the message (`sentBy`).
     * @return EventFilter|null
    */
    public function getFilter(): ?EventFilter {
        $val = $this->getBackingStore()->get('filter');
        if (is_null($val) || $val instanceof EventFilter) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'filter'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return EventTrigger_kind|null
    */
    public function getKind(): ?EventTrigger_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof EventTrigger_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the selection property value. The System or customer Event that starts an Automation.
     * @return AutomationStartSelection|null
    */
    public function getSelection(): ?AutomationStartSelection {
        $val = $this->getBackingStore()->get('selection');
        if (is_null($val) || $val instanceof AutomationStartSelection) {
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
     * Sets the cooldownHours property value. Under `again`, the least time in hours from the beginning of a contact's previous enrollmentto the next; an entry sooner is skipped as `cooldown`
     * @param int|null $value Value to set for the cooldownHours property.
    */
    public function setCooldownHours(?int $value): void {
        $this->getBackingStore()->set('cooldownHours', $value);
    }

    /**
     * Sets the enrollmentKey property value. The Enrollment key (ADR 0165): a property of the triggering Event, such as `order_id`, bywhose value a contact may have several active enrollments at once, one per value; the entrypolicy and the cooldown count per value. An Event without the property enrolls no one and isskipped as `no_enrollment_key`; a contact has at most 10 active enrollments and 10 begun in aday, past which an entry is skipped as `enrollment_ceiling`. An exit or goal Event carrying theproperty ends only the enrollment of its value. Empty, a contact has one active enrollment.
     * @param string|null $value Value to set for the enrollmentKey property.
    */
    public function setEnrollmentKey(?string $value): void {
        $this->getBackingStore()->set('enrollmentKey', $value);
    }

    /**
     * Sets the entryPolicy property value. Whether a contact enrolls again, after its previous enrollment ended, on a later Event or arule's enroll action
     * @param EntryPolicy|null $value Value to set for the entryPolicy property.
    */
    public function setEntryPolicy(?EntryPolicy $value): void {
        $this->getBackingStore()->set('entryPolicy', $value);
    }

    /**
     * Sets the filter property value. The tests of the Event's own properties it must pass; absent, every Event of the actionenrolls. Equality tests of `tag` on contact.tagged and contact.untagged must name a Tag ofthe Workspace. Equality tests of `customFieldKey` on contact.field_changed must name aCustom field of the Workspace. On a message's sent, delivery and engagement Events it mayname the Broadcast or Automation thatsent the message (`sentBy`).
     * @param EventFilter|null $value Value to set for the filter property.
    */
    public function setFilter(?EventFilter $value): void {
        $this->getBackingStore()->set('filter', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param EventTrigger_kind|null $value Value to set for the kind property.
    */
    public function setKind(?EventTrigger_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the selection property value. The System or customer Event that starts an Automation.
     * @param AutomationStartSelection|null $value Value to set for the selection property.
    */
    public function setSelection(?AutomationStartSelection $value): void {
        $this->getBackingStore()->set('selection', $value);
    }

}
