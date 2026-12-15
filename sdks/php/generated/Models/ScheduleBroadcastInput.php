<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Request body for scheduling a broadcast. The broadcast's Revision is the request's `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled.
*/
class ScheduleBroadcastInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ScheduleBroadcastInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ScheduleBroadcastInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ScheduleBroadcastInput {
        return new ScheduleBroadcastInput();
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
            'schedule' => fn(ParseNode $n) => $o->setSchedule($n->getObjectValue([BroadcastScheduleInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the schedule property value. When the broadcast should be sent
     * @return BroadcastScheduleInput|null
    */
    public function getSchedule(): ?BroadcastScheduleInput {
        $val = $this->getBackingStore()->get('schedule');
        if (is_null($val) || $val instanceof BroadcastScheduleInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'schedule'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('schedule', $this->getSchedule());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the schedule property value. When the broadcast should be sent
     * @param BroadcastScheduleInput|null $value Value to set for the schedule property.
    */
    public function setSchedule(?BroadcastScheduleInput $value): void {
        $this->getBackingStore()->set('schedule', $value);
    }

}
