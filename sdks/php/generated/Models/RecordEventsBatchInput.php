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
 * Request body for recording events one by one with per-item results
*/
class RecordEventsBatchInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RecordEventsBatchInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RecordEventsBatchInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RecordEventsBatchInput {
        return new RecordEventsBatchInput();
    }

    /**
     * Gets the backfill property value. Load history: the events are only recorded, so segments see them but no Automationenrolls on them and no webhook endpoint receives them. Use it to bring the events ofan earlier system into a new setup. Defaults to false.
     * @return bool|null
    */
    public function getBackfill(): ?bool {
        $val = $this->getBackingStore()->get('backfill');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'backfill'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the events property value. Events to record, at most 1000
     * @return array<EventInput>|null
    */
    public function getEvents(): ?array {
        $val = $this->getBackingStore()->get('events');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EventInput::class);
            /** @var array<EventInput>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'events'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'backfill' => fn(ParseNode $n) => $o->setBackfill($n->getBooleanValue()),
            'events' => fn(ParseNode $n) => $o->setEvents($n->getCollectionOfObjectValues([EventInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeBooleanValue('backfill', $this->getBackfill());
        $writer->writeCollectionOfObjectValues('events', $this->getEvents());
    }

    /**
     * Sets the backfill property value. Load history: the events are only recorded, so segments see them but no Automationenrolls on them and no webhook endpoint receives them. Use it to bring the events ofan earlier system into a new setup. Defaults to false.
     * @param bool|null $value Value to set for the backfill property.
    */
    public function setBackfill(?bool $value): void {
        $this->getBackingStore()->set('backfill', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the events property value. Events to record, at most 1000
     * @param array<EventInput>|null $value Value to set for the events property.
    */
    public function setEvents(?array $value): void {
        $this->getBackingStore()->set('events', $value);
    }

}
