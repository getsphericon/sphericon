<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Request body for scheduling a broadcast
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
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'scheduledAt' => fn(ParseNode $n) => $o->setScheduledAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the revision property value. The broadcast's `revision` the schedule was made on (ADR 0119): the one of what the person scheduling was shown, so a broadcast changed since is a 409 revision_changed and is not scheduled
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
     * Gets the scheduledAt property value. When the broadcast should be sent
     * @return DateTime|null
    */
    public function getScheduledAt(): ?DateTime {
        $val = $this->getBackingStore()->get('scheduledAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'scheduledAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeDateTimeValue('scheduledAt', $this->getScheduledAt());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the revision property value. The broadcast's `revision` the schedule was made on (ADR 0119): the one of what the person scheduling was shown, so a broadcast changed since is a 409 revision_changed and is not scheduled
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the scheduledAt property value. When the broadcast should be sent
     * @param DateTime|null $value Value to set for the scheduledAt property.
    */
    public function setScheduledAt(?DateTime $value): void {
        $this->getBackingStore()->set('scheduledAt', $value);
    }

}
