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
 * Request body for upserting contacts in batch
*/
class UpsertContactsInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new UpsertContactsInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return UpsertContactsInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): UpsertContactsInput {
        return new UpsertContactsInput();
    }

    /**
     * Gets the backfill property value. Load history: the contacts, their tags and their consent are written as in any other call, butthe events this records are history, so segments see them and no Automation, Rule or webhookendpoint reacts to them. Use it to bring the contacts of an earlier system into a new setup,then their events with `backfill` on `POST /events`. Defaults to false.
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
     * Gets the contacts property value. Contacts to upsert, at most 1000
     * @return array<UpsertContactInput>|null
    */
    public function getContacts(): ?array {
        $val = $this->getBackingStore()->get('contacts');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, UpsertContactInput::class);
            /** @var array<UpsertContactInput>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contacts'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'backfill' => fn(ParseNode $n) => $o->setBackfill($n->getBooleanValue()),
            'contacts' => fn(ParseNode $n) => $o->setContacts($n->getCollectionOfObjectValues([UpsertContactInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeBooleanValue('backfill', $this->getBackfill());
        $writer->writeCollectionOfObjectValues('contacts', $this->getContacts());
    }

    /**
     * Sets the backfill property value. Load history: the contacts, their tags and their consent are written as in any other call, butthe events this records are history, so segments see them and no Automation, Rule or webhookendpoint reacts to them. Use it to bring the contacts of an earlier system into a new setup,then their events with `backfill` on `POST /events`. Defaults to false.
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
     * Sets the contacts property value. Contacts to upsert, at most 1000
     * @param array<UpsertContactInput>|null $value Value to set for the contacts property.
    */
    public function setContacts(?array $value): void {
        $this->getBackingStore()->set('contacts', $value);
    }

}
