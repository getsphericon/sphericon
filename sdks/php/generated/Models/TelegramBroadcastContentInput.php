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
 * Telegram's content of a Broadcast (ADR 0078), the same Message content as a Telegram step. Oncreate an omitted field takes its default (an empty text, no image, no buttons, the link previewon, no unsubscribe button); on update an omitted field keeps its value.
*/
class TelegramBroadcastContentInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TelegramBroadcastContentInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TelegramBroadcastContentInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TelegramBroadcastContentInput {
        return new TelegramBroadcastContentInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the buttons property value. Up to 8 link buttons under the message, one per row, in order. An empty list removes them.
     * @return array<TelegramButtonInput>|null
    */
    public function getButtons(): ?array {
        $val = $this->getBackingStore()->get('buttons');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, TelegramButtonInput::class);
            /** @var array<TelegramButtonInput>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'buttons'");
    }

    /**
     * Gets the channel property value. The Channel the content is for: the Broadcast's own, which an update cannot change
     * @return TelegramBroadcastContentInput_channel|null
    */
    public function getChannel(): ?TelegramBroadcastContentInput_channel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof TelegramBroadcastContentInput_channel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'buttons' => fn(ParseNode $n) => $o->setButtons($n->getCollectionOfObjectValues([TelegramButtonInput::class, 'createFromDiscriminatorValue'])),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(TelegramBroadcastContentInput_channel::class)),
            'imageUrl' => fn(ParseNode $n) => $o->setImageUrl($n->getStringValue()),
            'linkPreview' => fn(ParseNode $n) => $o->setLinkPreview($n->getBooleanValue()),
            'text' => fn(ParseNode $n) => $o->setText($n->getStringValue()),
            'unsubscribeButton' => fn(ParseNode $n) => $o->setUnsubscribeButton($n->getStringValue()),
        ];
    }

    /**
     * Gets the imageUrl property value. An https image sent with the message; the text becomes its caption, of at most 1024 characters as written. An empty string removes the image.
     * @return string|null
    */
    public function getImageUrl(): ?string {
        $val = $this->getBackingStore()->get('imageUrl');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'imageUrl'");
    }

    /**
     * Gets the linkPreview property value. Whether a link in the text unfolds a preview. On when omitted; no effect with an image.
     * @return bool|null
    */
    public function getLinkPreview(): ?bool {
        $val = $this->getBackingStore()->get('linkPreview');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'linkPreview'");
    }

    /**
     * Gets the text property value. The message text in Telegram's HTML subset (b, i, u, s, a, code, pre, tg-spoiler, blockquote) with Liquid merge tags, at most 4096 characters as written (Schedule refuses a longer one). Nothing is appended to it.
     * @return string|null
    */
    public function getText(): ?string {
        $val = $this->getBackingStore()->get('text');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'text'");
    }

    /**
     * Gets the unsubscribeButton property value. The label of an unsubscribe button under the message, up to 64 characters. Pressing it is the person's Channel-wide Telegram opt-out. An empty string removes the button.
     * @return string|null
    */
    public function getUnsubscribeButton(): ?string {
        $val = $this->getBackingStore()->get('unsubscribeButton');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unsubscribeButton'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('buttons', $this->getButtons());
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeStringValue('imageUrl', $this->getImageUrl());
        $writer->writeBooleanValue('linkPreview', $this->getLinkPreview());
        $writer->writeStringValue('text', $this->getText());
        $writer->writeStringValue('unsubscribeButton', $this->getUnsubscribeButton());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the buttons property value. Up to 8 link buttons under the message, one per row, in order. An empty list removes them.
     * @param array<TelegramButtonInput>|null $value Value to set for the buttons property.
    */
    public function setButtons(?array $value): void {
        $this->getBackingStore()->set('buttons', $value);
    }

    /**
     * Sets the channel property value. The Channel the content is for: the Broadcast's own, which an update cannot change
     * @param TelegramBroadcastContentInput_channel|null $value Value to set for the channel property.
    */
    public function setChannel(?TelegramBroadcastContentInput_channel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the imageUrl property value. An https image sent with the message; the text becomes its caption, of at most 1024 characters as written. An empty string removes the image.
     * @param string|null $value Value to set for the imageUrl property.
    */
    public function setImageUrl(?string $value): void {
        $this->getBackingStore()->set('imageUrl', $value);
    }

    /**
     * Sets the linkPreview property value. Whether a link in the text unfolds a preview. On when omitted; no effect with an image.
     * @param bool|null $value Value to set for the linkPreview property.
    */
    public function setLinkPreview(?bool $value): void {
        $this->getBackingStore()->set('linkPreview', $value);
    }

    /**
     * Sets the text property value. The message text in Telegram's HTML subset (b, i, u, s, a, code, pre, tg-spoiler, blockquote) with Liquid merge tags, at most 4096 characters as written (Schedule refuses a longer one). Nothing is appended to it.
     * @param string|null $value Value to set for the text property.
    */
    public function setText(?string $value): void {
        $this->getBackingStore()->set('text', $value);
    }

    /**
     * Sets the unsubscribeButton property value. The label of an unsubscribe button under the message, up to 64 characters. Pressing it is the person's Channel-wide Telegram opt-out. An empty string removes the button.
     * @param string|null $value Value to set for the unsubscribeButton property.
    */
    public function setUnsubscribeButton(?string $value): void {
        $this->getBackingStore()->set('unsubscribeButton', $value);
    }

}
